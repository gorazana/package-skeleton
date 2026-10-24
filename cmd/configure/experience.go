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
	ui := &formPresenter{UI: terminal.New(input, output, policy), previewOnly: options.DryRun}
	// Start on a clearly separated block: the studio usually follows git clone
	// or go run output in the same terminal.
	if err := ui.Banner("GORAZANA · Package studio",
		"Create your own Goravel package from this template.",
		"A few questions follow; each one explains what it means.",
		"You will see a summary before anything is written. Press Ctrl+C or type :cancel to stop at any time.",
	); err != nil {
		return err
	}
	return configureExperience(ctx, source, answers{identityInput: identity, options: options, packageDerived: options.Package == "", outputDerived: options.Output == ""}, ui, scaffold.Generate)
}

type formPresenter struct {
	*terminal.UI
	previewOnly bool
}

// Families describe what a package is for, in the words of its user.
var familyChoices = []terminal.Option{
	{Label: "Goravel package (recommended)", Value: "framework", Help: "Adds a feature to Goravel apps: settings, routes, database tables and commands, plus a test app."},
	{Label: "Plain Go library", Value: "library", Help: "Reusable Go code that works in any Go project; it does not need Goravel."},
	{Label: "Web API", Value: "api", Help: "Adds HTTP endpoints (routes, controllers, input validation) to a Goravel app; no database example."},
	{Label: "Business module", Value: "domain", Help: "A complete feature such as billing or inventory: services, routes and database tables."},
	{Label: "Admin panel backend", Value: "admin", Help: "Like a business module, with a place reserved for admin screens you add later."},
	{Label: "Service connector", Value: "adapter", Help: "Connects Goravel to an outside service (payments, email, storage); starts with no examples."},
	{Label: "Developer tool", Value: "tool", Help: "Adds Artisan console commands for developers; no routes or database."},
}

var deliveryChoices = []terminal.Option{
	{Label: "Go dependency, apps may copy chosen files (recommended)", Value: "hybrid", Help: "Apps install and update it with go get, and can copy files like settings to customise them."},
	{Label: "Go dependency only", Value: "embedded", Help: "Apps install and update it with go get; nothing is ever copied into the app."},
	{Label: "Copy all the code into each app", Value: "application-owned", Help: "Installing gives the app its own editable copy of the code; updates are then up to the app."},
}

func (p *formPresenter) Collect(ctx context.Context, state *answers) error {
	o := &state.options
	if state.customModule {
		value, err := p.WithHint("The full import path people will use, for example example.com/team/billing.").Input(ctx, "Go module path", o.Module, func(value string) error {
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
		ownerHint := "This becomes part of the import path github.com/<account>/<name>. Nothing is created on GitHub. Keep gorazana for a Gorazana package."
		nameHint := "A short lowercase name for the package and its GitHub repository, such as billing or media."
		if p.Mode() == terminal.Rich {
			if err := p.Form(ctx, huh.NewGroup(
				huh.NewInput().Title("Your GitHub account or organization").Description(ownerHint).Value(&state.owner).Validate(validateOwner),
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
			owner, err := p.WithHint("Step 1 of 4 · Name your package.\n" + ownerHint).Input(ctx, "Your GitHub account or organization", state.owner, validateOwner)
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
	identifierHint := "The name used in Go code, for example " + o.Package + ".Service. The suggestion is usually right."
	describeHint := "One sentence shown in the README, for example \"Invoices and payments for Goravel apps\"."
	authorHint := "Your name or your team's name, shown as the maintainer."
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
	value, err := p.WithHint("Step 3 of 4 · Choose what you are building. This picks sensible starting code; you can add or remove code later.").Select(ctx, "What kind of package is this?", familyChoices, family)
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
		delivery, err = p.WithHint("How apps receive your package. Choose the recommended option if unsure.").Select(ctx, "How should apps install it?", deliveryChoices, delivery)
		if err != nil {
			return err
		}
		o.Profile.Delivery = scaffold.DeliveryMode(delivery)
		components, err := scaffold.ResolveComponents(o.Profile.Family, o.Components, o.ComponentsSelected)
		if err != nil {
			return err
		}
		components, err = p.WithHint("Working example code to start from. Keep, change or delete it later. Already ticked: the usual examples for your package type.").MultiSelect(ctx, "Which example code should be included?", []terminal.Option{
			{Label: "Web route", Value: "http", Help: "an HTTP endpoint with a controller and input checks"},
			{Label: "Database", Value: "database", Help: "a table (migration), a model, and code to save and find records"},
			{Label: "Console command", Value: "commands", Help: "an example Artisan command"},
		}, components)
		if err != nil {
			return err
		}
		o.ComponentsSelected = true
		o.Components = components
		nativeChoices := []terminal.Option{}
		for _, capability := range scaffold.NativeCatalogue() {
			nativeChoices = append(nativeChoices, terminal.Option{Label: capability.Name, Value: capability.Name, Help: capability.Description})
		}
		native, err := p.WithHint("Tick only the built-in Goravel services your code will call, such as cache or log. Apps using your package must have them set up. If unsure, tick nothing: you can add them later.").MultiSelect(ctx, "Which Goravel services will your package use?", nativeChoices, o.Native)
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
				groups = []string{"config", "provider", "stubs"}
				if database {
					groups = append(groups, "migrations")
				}
			}
			choices := []terminal.Option{
				{Label: "Settings file", Value: "config", Help: "lets apps change options such as names, limits and switches"},
				{Label: "Service provider", Value: "provider", Help: "advanced: lets apps change how the package starts up"},
				{Label: "Text templates", Value: "stubs", Help: "lets apps reword messages the package produces"},
			}
			if database {
				choices = append(choices, terminal.Option{Label: "Database migrations", Value: "migrations", Help: "lets apps edit the table definitions; never run automatically"})
			} else {
				kept := []string{}
				for _, group := range groups {
					if group != "migrations" {
						kept = append(kept, group)
					}
				}
				groups = kept
			}
			groups, err = p.WithHint("Apps can copy these files into their own project and edit them, without changing your package. The usual choices are already ticked.").MultiSelect(ctx, "Which files may apps copy and customise?", choices, groups)
			if err != nil {
				return err
			}
			o.PublishSelected = true
			o.PublishGroups = groups
		}
		if database {
			enabled, err := p.WithHint("If yes, apps get the example table automatically the next time they run their own migrations. Setup never changes a database by itself. Choose No if unsure.").Confirm(ctx, "Switch on the example database table by default?", o.WithMigrations)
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
			allowed, err := p.WithHint("If yes, apps get a command that copies all of your package's code into the app so they can edit it freely. Choose No if unsure.").Confirm(ctx, "Allow apps to take over the full source code later?", o.AllowSourceOwnership)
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
		mode, err = p.WithHint("Step 4 of 4 · If you cloned this template just for your new package, choose this folder.").Select(ctx, "Where should your package be created?", []terminal.Option{
			{Label: "Right here, in this folder", Value: "in-place", Help: "turns this copy of the template into your package (keeps Git history)"},
			{Label: "In a new, separate folder", Value: "copy", Help: "leaves this template untouched"},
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
		value, err = p.WithHint("The new folder must not exist yet. A relative path such as ../billing is created next to this folder.").Input(ctx, "Folder for the new package", o.Output, nil)
		if err != nil {
			return err
		}
		o.Output = value
		state.outputDerived = false
	}
	return nil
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
			return choice.Label
		}
	}
	return value
}

func (p *formPresenter) Review(ctx context.Context, r scaffold.Result) (string, error) {
	location := r.Output + " (new folder)"
	if r.InPlace {
		location = r.Output + " (this folder; Git history kept)"
	}
	rows := []terminal.Row{
		{Label: "Import path", Value: r.Module},
		{Label: "Go package name", Value: r.Package},
		{Label: "Package type", Value: choiceLabel(familyChoices, string(r.Family)) + " (" + string(r.Family) + ")"},
		{Label: "Installed as", Value: choiceLabel(deliveryChoices, string(r.Delivery)) + " (" + string(r.Delivery) + ")"},
		{Label: "Example code", Value: listOrNone(r.Components)},
		{Label: "Files apps may copy", Value: listOrNone(r.PublishGroups)},
		{Label: "Goravel services used", Value: listOrNone(r.Native)},
		{Label: "Apps may take over code", Value: yesNo(r.AllowSourceOwnership)},
		{Label: "Location", Value: location},
		{Label: "Files to write", Value: strconv.Itoa(len(r.Files))},
		{Label: "Database changes", Value: "none — setup never runs migrations"},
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
		{Label: "Cancel and exit", Value: "cancel", Help: "nothing is changed"},
		{Label: "Go back and change my answers", Value: "edit"},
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
