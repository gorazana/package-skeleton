package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"

	"github.com/gorazana/package-skeleton/internal/scaffold"
	"github.com/gorazana/package-skeleton/internal/terminal"
)

type configurationPresenter interface {
	Collect(context.Context, *answers) error
	Review(context.Context, scaffold.Result) (string, error)
	Invalid(context.Context, error) error
	Done(scaffold.Result) error
}
type generator func(string, scaffold.Options) (scaffold.Result, error)

// configureExperience separates presentation from the only mutating operation.
// Every apply follows a fresh validated dry-run and an explicit confirmation.
func configureExperience(ctx context.Context, source string, state answers, ui configurationPresenter, generate generator) error {
	previewOnly := state.options.DryRun
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := ui.Collect(ctx, &state); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		preview := state.options
		preview.DryRun = true
		result, err := generate(source, preview)
		if err != nil {
			if nextErr := ui.Invalid(ctx, err); nextErr != nil {
				return nextErr
			}
			continue
		}
		action, err := ui.Review(ctx, result)
		if err != nil {
			return err
		}
		switch action {
		case "edit":
			continue
		case "cancel":
			return terminal.ErrCancelled
		case "apply":
		default:
			return fmt.Errorf("unknown setup decision %q", action)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if previewOnly {
			return ui.Done(result)
		}
		apply := state.options
		apply.DryRun = false
		result, err = generate(source, apply)
		if err != nil {
			return err
		}
		return ui.Done(result)
	}
}

func runExperience(ctx context.Context, source string, options scaffold.Options, identity identityInput, input io.Reader, output io.Writer, policy terminal.Policy) error {
	defaults, err := scaffold.ReadDefaults(source)
	if err != nil {
		return err
	}
	if options.Description == "" {
		options.Description = defaults.Description
	}
	if options.Author == "" {
		options.Author = defaults.Author
	}
	if identity.owner == "" {
		identity.owner = "gorazana"
	}
	if identity.repository == "" {
		identity.repository = initialRepository(source, options)
		if identity.repository == "package-skeleton" || identity.repository == "goravel-example" {
			identity.repository = "example"
		}
	}
	ui := &formPresenter{UI: terminal.New(input, output, policy), previewOnly: options.DryRun, source: source}
	// Start on a clearly separated block: the studio usually follows git clone
	// or go run output in the same terminal.
	cancelHint := "Ctrl+C to cancel."
	if policy.Mode == terminal.Plain {
		cancelHint = "Enter keeps defaults; :cancel stops setup."
	}
	if err := ui.Banner("GORAZANA · Package studio",
		"Create a Goravel package or Go library.",
		"Review before writing. "+cancelHint,
	); err != nil {
		return err
	}
	return configureExperience(ctx, source, answers{identityInput: identity, options: options, packageDerived: options.Package == "", outputDerived: options.Output == ""}, ui, scaffold.Generate)
}

type formPresenter struct {
	*terminal.UI
	previewOnly bool
	source      string
}

// Families describe what a package is for, in the words of its user.
var familyChoices = []terminal.Option{
	{Label: "Goravel package (recommended)", Value: "framework", Help: "Full Goravel starter with a test app"},
	{Label: "Plain Go library", Value: "library", Help: "Standalone Go code; no Goravel required"},
	{Label: "Web API", Value: "api", Help: "HTTP endpoints with input validation"},
	{Label: "Business module", Value: "domain", Help: "Services, routes and database examples"},
	{Label: "Admin panel backend", Value: "admin", Help: "Business module with an admin placeholder"},
	{Label: "Service connector", Value: "adapter", Help: "External-service integration; no examples"},
	{Label: "Developer tool", Value: "tool", Help: "Artisan commands; no routes or database"},
}

var deliveryChoices = []terminal.Option{
	{Label: "Dependency + customisable files (recommended)", Value: "hybrid", Help: "go get; apps can copy files"},
	{Label: "Go dependency only", Value: "embedded", Help: "go get; no file publishing"},
	{Label: "App-owned source", Value: "application-owned", Help: "App maintains its own editable copy"},
}

// These are display hints only: Goravel's registry remains the source of
// available services. New services retain their upstream description.
var nativeHints = map[string]string{
	"ai": "AI models", "artisan": "Console commands", "auth": "JWT and session authentication",
	"cache": "Cached values", "config": "Configuration values", "crypt": "Encryption and decryption",
	"db": "Database queries", "event": "Events and listeners", "gate": "Authorization",
	"grpc": "gRPC clients and servers", "hash": "Password hashing", "http": "HTTP client",
	"lang": "Translations", "log": "Logging", "mail": "Email", "orm": "Models and relationships",
	"process": "External processes", "queue": "Background jobs", "rate_limiter": "Request rate limits",
	"route": "HTTP routing", "schedule": "Scheduled tasks", "schema": "Schema and migrations",
	"seeder": "Database seed data", "session": "Session data", "storage": "File storage",
	"telemetry": "Distributed tracing", "testing": "Testing tools", "validation": "Input validation",
	"view": "HTML templates",
}

func nativeHelp(capability scaffold.NativeCapability) string {
	if hint, ok := nativeHints[capability.Name]; ok {
		return hint
	}
	return capability.Description
}

func (p *formPresenter) Collect(ctx context.Context, state *answers) error {
	o := &state.options
	if state.customModule {
		value, err := p.WithHint("Import path, e.g. example.com/team/billing.").Input(ctx, "Go module path", o.Module, func(value string) error {
			if !strings.Contains(value, "/") {
				return errors.New("enter a complete Go module path, such as example.com/team/billing")
			}
			return nil
		})
		if err != nil {
			return err
		}
		o.Module = value
		state.repository = moduleRepository(value)
	} else {
		ownerHint := "Used in github.com/owner/name. No repository is created."
		nameHint := "Repository name, e.g. billing or media."
		if p.Mode() == terminal.Rich {
			if err := p.Form(ctx, huh.NewGroup(
				huh.NewInput().Title("GitHub owner").Description(ownerHint).Value(&state.owner).Validate(validateOwner),
				huh.NewInput().Title("Package name").Description(nameHint).Value(&state.repository).Validate(func(value string) error {
					if !validRepository(value) {
						return errors.New(repositoryRequirements)
					}
					return nil
				}),
			).Title("Step 1 of 4 · Name your package")); err != nil {
				return err
			}
		} else {
			owner, err := p.WithHint("Step 1 of 4 · Name your package.\n"+ownerHint).Input(ctx, "GitHub owner", state.owner, validateOwner)
			if err != nil {
				return err
			}
			state.owner = owner
			repository, err := p.WithHint(nameHint).Input(ctx, "Package name", state.repository, func(value string) error {
				if !validRepository(value) {
					return errors.New(repositoryRequirements)
				}
				return nil
			})
			if err != nil {
				return err
			}
			state.repository = repository
		}
		o.Module = githubModule(state.owner, state.repository)
	}
	if state.packageDerived {
		o.Package = suggestedPackage(state.repository)
	}
	identifierHint := "Used in Go code: " + o.Package + ".Service."
	describeHint := "One sentence for the README."
	authorHint := "Maintainer name shown in the README."
	if p.Mode() == terminal.Rich {
		if err := p.Form(ctx, huh.NewGroup(
			huh.NewInput().Title("Go package name").Description(identifierHint).Value(&o.Package),
			huh.NewInput().Title("Short description").Description(describeHint).Value(&o.Description),
			huh.NewInput().Title("Author or team").Description(authorHint).Value(&o.Author),
		).Title("Step 2 of 4 · Describe it")); err != nil {
			return err
		}
	} else {
		for _, question := range []struct {
			label, hint string
			value       *string
		}{{"Go package name", "Step 2 of 4 · Describe it.\n" + identifierHint, &o.Package}, {"Short description", describeHint, &o.Description}, {"Author or team", authorHint, &o.Author}} {
			answer, err := p.WithHint(question.hint).Input(ctx, question.label, *question.value, nil)
			if err != nil {
				return err
			}
			*question.value = answer
		}
	}
	state.packageDerived = false
	family := string(o.Profile.Family)
	if family == "" {
		family = "framework"
	}
	value, err := p.WithHint("Step 3 of 4 · Choose your starting code.").Select(ctx, "What kind of package is this?", familyChoices, family)
	if err != nil {
		return err
	}
	o.Profile.Family = scaffold.PackageFamily(value)
	if o.Profile.Family == scaffold.FamilyLibrary {
		o.ComponentsSelected = true
		o.Components = []string{}
		o.SourceOwnershipSelected = true
		o.AllowSourceOwnership = false
		o.Profile.Delivery = scaffold.DeliveryEmbedded
		o.Native = []string{}
		o.PublishSelected = true
		o.PublishGroups = []string{}
		o.WithMigrations = false
		if o.InPlace {
			if err := p.Line("A plain Go library is created in a new folder, so this Goravel template stays unchanged."); err != nil {
				return err
			}
			o.InPlace = false
		}
	} else {
		delivery := string(o.Profile.Delivery)
		if delivery == "" {
			delivery = "hybrid"
		}
		delivery, err = p.WithHint("Choose how apps receive your package.").Select(ctx, "How should apps install it?", deliveryChoices, delivery)
		if err != nil {
			return err
		}
		o.Profile.Delivery = scaffold.DeliveryMode(delivery)
		components := []string{}
		if !o.NoExample {
			components, err = scaffold.ResolveComponents(o.Profile.Family, o.Components, o.ComponentsSelected)
			if err != nil {
				return err
			}
			components, err = p.WithHint("Suggested examples are selected. Leave empty to keep the service example only.").MultiSelect(ctx, "Include examples", []terminal.Option{
				{Label: "Web route", Value: "http", Help: "Route, controller and input validation"},
				{Label: "Database", Value: "database", Help: "Migration, model and data access"},
				{Label: "Console command", Value: "commands", Help: "Artisan command"},
			}, components)
			if err != nil {
				return err
			}
		}
		o.ComponentsSelected = true
		o.Components = components
		nativeChoices := []terminal.Option{}
		for _, capability := range scaffold.NativeCatalogue() {
			nativeChoices = append(nativeChoices, terminal.Option{Label: capability.Name, Value: capability.Name, Help: nativeHelp(capability)})
		}
		native, err := p.WithHint("Select services your code calls. Apps must configure them. Leave empty if unsure.").MultiSelect(ctx, "Which Goravel services will your package use?", nativeChoices, o.Native)
		if err != nil {
			return err
		}
		o.Native = native
		database := false
		for _, component := range components {
			if component == "database" {
				database = true
			}
		}
		if o.Profile.Delivery == scaffold.DeliveryEmbedded {
			o.PublishSelected = true
			o.PublishGroups = []string{}
		} else {
			groups := o.PublishGroups
			if !o.PublishSelected {
				groups = []string{"config", "provider"}
				if !o.NoExample {
					groups = append(groups, "stubs")
				}
				if database {
					groups = append(groups, "migrations")
				}
			}
			choices := []terminal.Option{
				{Label: "Settings file", Value: "config", Help: "App-specific settings"},
				{Label: "Service provider", Value: "provider", Help: "Custom startup behaviour (advanced)"},
			}
			if !o.NoExample {
				choices = append(choices, terminal.Option{Label: "Text templates", Value: "stubs", Help: "Custom message templates"})
			}
			if database {
				choices = append(choices, terminal.Option{Label: "Database migrations", Value: "migrations", Help: "Editable table definitions; copied only"})
			} else {
				kept := []string{}
				for _, group := range groups {
					if group != "migrations" {
						kept = append(kept, group)
					}
				}
				groups = kept
			}
			groups, err = p.WithHint("Apps can copy and edit these files. Suggested files are selected.").MultiSelect(ctx, "Which files may apps copy and customise?", choices, groups)
			if err != nil {
				return err
			}
			o.PublishSelected = true
			o.PublishGroups = groups
		}
		if database {
			enabled, err := p.WithHint("Runs when the app runs its migrations. Setup runs none.").Confirm(ctx, "Enable example migrations by default?", o.WithMigrations)
			if err != nil {
				return err
			}
			o.WithMigrations = enabled
		} else {
			o.WithMigrations = false
		}
		o.SourceOwnershipSelected = true
		if o.Profile.Delivery == scaffold.DeliveryApplicationOwned {
			o.AllowSourceOwnership = true
		} else {
			allowed, err := p.WithHint("Apps can copy the full source and maintain it themselves.").Confirm(ctx, "Allow full-source copying?", o.AllowSourceOwnership)
			if err != nil {
				return err
			}
			o.AllowSourceOwnership = allowed
		}
	}
	mode := "copy"
	if o.InPlace {
		mode = "in-place"
	}
	if o.Profile.Family != scaffold.FamilyLibrary {
		mode, err = p.WithHint("Step 4 of 4 · Choose a destination.").Select(ctx, "Where should your package be created?", []terminal.Option{
			{Label: "This folder", Value: "in-place", Help: "turns this copy of the template into your package (keeps Git history)"},
			{Label: "Create in a new folder", Value: "copy", Help: "keeps this template unchanged"},
		}, mode)
		if err != nil {
			return err
		}
	}
	o.InPlace = mode == "in-place"
	if o.InPlace {
		o.Output = ""
	} else {
		if o.Output == "" || state.outputDerived {
			o.Output = filepath.Join("..", state.repository)
		}
		value, err = p.destination(ctx, p.source, o.Output)
		if err != nil {
			return err
		}
		o.Output = value
		state.outputDerived = false
	}
	return nil
}

func migrationDefault(enabled bool) string {
	if enabled {
		return "enabled by default"
	}
	return "disabled by default"
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

func listOrNone(values []string) string {
	if len(values) == 0 {
		return "none"
	}
	return strings.Join(values, ", ")
}

func choiceLabel(choices []terminal.Option, value string) string {
	for _, choice := range choices {
		if choice.Value == value {
			return strings.TrimSuffix(choice.Label, " (recommended)")
		}
	}
	return value
}

func (p *formPresenter) Review(ctx context.Context, r scaffold.Result) (string, error) {
	mode := "New folder"
	locationLabel := "Folder to create"
	if r.InPlace {
		mode = "This folder; Git history kept"
		locationLabel = "Location"
	}
	rows := []terminal.Row{
		{Label: "Import path", Value: r.Module},
		{Label: "Go package name", Value: r.Package},
		{Label: "Package type", Value: choiceLabel(familyChoices, string(r.Family))},
		{Label: "Installed as", Value: choiceLabel(deliveryChoices, string(r.Delivery))},
		{Label: "Example code", Value: listOrNone(r.Components)},
		{Label: "Files apps may copy", Value: listOrNone(r.PublishGroups)},
		{Label: "Goravel services used", Value: listOrNone(r.Native)},
		{Label: "Apps may take over code", Value: yesNo(r.AllowSourceOwnership)},
		{Label: locationLabel, Value: r.Output},
		{Label: "Mode", Value: mode},
		{Label: "Files to write", Value: strconv.Itoa(len(r.Files))},
		{Label: "Example migrations", Value: migrationDefault(r.WithMigrations)},
		{Label: "Database changes", Value: "none — setup never runs migrations"},
	}
	if r.InPlace {
		rows = append(rows, terminal.Row{Label: "Template paths to remove", Value: strconv.Itoa(len(r.Removed))})
	}
	if err := p.Summary("Please check your choices", rows); err != nil {
		return "", err
	}
	label := "Create the package"
	if r.InPlace {
		label = "Create the package in this folder"
	}
	if p.previewOnly {
		label = "Finish the preview (nothing is written)"
	}
	return p.WithHint("Nothing has been written yet.").Select(ctx, "Ready?", []terminal.Option{
		{Label: "Cancel", Value: "cancel", Help: "nothing is changed"},
		{Label: "Edit answers", Value: "edit"},
		{Label: label, Value: "apply"},
	}, "cancel")
}
func (p *formPresenter) Invalid(ctx context.Context, cause error) error {
	if err := p.Line("These answers cannot be used together: " + cause.Error()); err != nil {
		return err
	}
	retry, err := p.Confirm(ctx, "Go back and change your answers?", true)
	if err != nil {
		return err
	}
	if !retry {
		return terminal.ErrCancelled
	}
	return nil
}
func (p *formPresenter) Done(r scaffold.Result) error {
	if r.DryRun {
		return p.Line("Preview finished. No files were changed.")
	}
	next := "Open README.md for next steps, then run make test to check everything works."
	if r.Family == scaffold.FamilyLibrary {
		next = "cd into the folder, read README.md, then run make test."
	}
	return p.Summary("Your package is ready", []terminal.Row{{Label: "Import path", Value: r.Module}, {Label: "Folder", Value: r.Output}, {Label: "Next", Value: next}})
}
