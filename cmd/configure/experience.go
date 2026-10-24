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
	if err := ui.Line("GORAZANA  /  Package studio"); err != nil {
		return err
	}
	if err := ui.Line("Build on Goravel. Own what you build. Changes are previewed before confirmation."); err != nil {
		return err
	}
	return configureExperience(ctx, source, answers{identityInput: identity, options: options, packageDerived: options.Package == "", outputDerived: options.Output == ""}, ui, scaffold.Generate)
}

type formPresenter struct {
	*terminal.UI
	previewOnly bool
}

func (p *formPresenter) Collect(ctx context.Context, state *answers) error {
	o := &state.options
	if state.customModule {
		value, err := p.Input(ctx, "Go module path", o.Module, func(value string) error {
			if !strings.Contains(value, "/") {
				return errors.New("enter a complete Go module path")
			}
			return nil
		})
		if err != nil {
			return err
		}
		o.Module = value
		state.repository = moduleRepository(value)
	} else {
		if p.Mode() == terminal.Rich {
			if err := p.Form(ctx, huh.NewGroup(
				huh.NewInput().Title("GitHub account or organization").Description("Used in the Go module path; no account or repository is created.").Value(&state.owner).Validate(validateOwner),
				huh.NewInput().Title("Repository name").Description("Short names such as media, audit or billing are recommended.").Value(&state.repository).Validate(func(value string) error {
					if !validRepository(value) {
						return errors.New(repositoryRequirements)
					}
					return nil
				}),
			).Title("01 / Package identity")); err != nil {
				return err
			}
		} else {
			owner, err := p.Input(ctx, "GitHub account or organization", state.owner, validateOwner)
			if err != nil {
				return err
			}
			state.owner = owner
			repository, err := p.Input(ctx, "Repository name", state.repository, func(value string) error {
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
	if p.Mode() == terminal.Rich {
		if err := p.Form(ctx, huh.NewGroup(
			huh.NewInput().Title("Go package identifier").Value(&o.Package),
			huh.NewInput().Title("Description").Value(&o.Description),
			huh.NewInput().Title("Maintainer").Value(&o.Author),
		).Title("02 / Public contract")); err != nil {
			return err
		}
	} else {
		for _, question := range []struct {
			label string
			value *string
		}{{"Go package identifier", &o.Package}, {"Description", &o.Description}, {"Maintainer", &o.Author}} {
			answer, err := p.Input(ctx, question.label, *question.value, nil)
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
	value, err := p.Select(ctx, "Package family", []terminal.Option{
		{Label: "Framework integration — native Goravel provider and workbench", Value: "framework"},
		{Label: "Go library — dependency-free core, no Goravel runtime", Value: "library"},
		{Label: "API package — HTTP endpoints and request validation", Value: "api"},
		{Label: "Domain module — services, HTTP and database examples", Value: "domain"},
		{Label: "Admin backend — domain foundation with frontend extension points", Value: "admin"},
		{Label: "Infrastructure adapter — lean native service integration", Value: "adapter"},
		{Label: "Developer tool — business commands without database or HTTP", Value: "tool"},
	}, family)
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
			if err := p.Line("A plain Go library is created in a new folder; the framework template is preserved."); err != nil {
				return err
			}
			o.InPlace = false
		}
	} else {
		delivery := string(o.Profile.Delivery)
		if delivery == "" {
			delivery = "hybrid"
		}
		delivery, err = p.Select(ctx, "Default installation and ownership", []terminal.Option{
			{Label: "Managed dependency plus selected publishable resources", Value: "hybrid"},
			{Label: "Embedded Go dependency; no resource publishing", Value: "embedded"},
			{Label: "Application-owned local source module at installation", Value: "application-owned"},
		}, delivery)
		if err != nil {
			return err
		}
		o.Profile.Delivery = scaffold.DeliveryMode(delivery)
		components, err := scaffold.ResolveComponents(o.Profile.Family, o.Components, o.ComponentsSelected)
		if err != nil {
			return err
		}
		components, err = p.MultiSelect(ctx, "Optional business examples", []terminal.Option{{Label: "HTTP routes, controller and validation", Value: "http"}, {Label: "Database model, migration, action and query", Value: "database"}, {Label: "Business Artisan command example", Value: "commands"}}, components)
		if err != nil {
			return err
		}
		o.ComponentsSelected = true
		o.Components = components
		native, err := p.MultiSelect(ctx, "Native Goravel services used by this package", []terminal.Option{
			{Label: "Configuration", Value: "config"}, {Label: "Logging", Value: "log"}, {Label: "Cache", Value: "cache"}, {Label: "Authentication", Value: "auth"}, {Label: "Authorization policies", Value: "gate"},
			{Label: "ORM and transactions", Value: "orm"}, {Label: "Events", Value: "event"}, {Label: "Queues", Value: "queue"}, {Label: "File storage", Value: "storage"}, {Label: "Scheduler", Value: "schedule"},
			{Label: "Mail", Value: "mail"}, {Label: "Validation", Value: "validation"}, {Label: "HTTP routing", Value: "route"}, {Label: "Password hashing", Value: "hash"}, {Label: "Encryption", Value: "crypt"},
		}, o.Native)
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
			choices := []terminal.Option{{Label: "Configuration defaults", Value: "config"}, {Label: "Service provider override", Value: "provider"}, {Label: "Editable generation stubs", Value: "stubs"}}
			if database {
				choices = append(choices, terminal.Option{Label: "Database migrations (never executed by setup)", Value: "migrations"})
			} else {
				kept := []string{}
				for _, group := range groups {
					if group != "migrations" {
						kept = append(kept, group)
					}
				}
				groups = kept
			}
			groups, err = p.MultiSelect(ctx, "Resources consumers may publish and own", choices, groups)
			if err != nil {
				return err
			}
			o.PublishSelected = true
			o.PublishGroups = groups
		}
		if database {
			enabled, err := p.Confirm(ctx, "Register example migrations by default? (does not execute them)", o.WithMigrations)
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
			allowed, err := p.Confirm(ctx, "Allow consumers to adopt the complete source into a local module?", o.AllowSourceOwnership)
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
		mode, err = p.Select(ctx, "Where should the generated package live?", []terminal.Option{{Label: "Configure this checkout in place (preserve Git history)", Value: "in-place"}, {Label: "Create a new folder (preserve this template)", Value: "copy"}}, mode)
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
		value, err = p.Input(ctx, "New package folder", o.Output, nil)
		if err != nil {
			return err
		}
		o.Output = value
		state.outputDerived = false
	}
	return nil
}
func (p *formPresenter) Review(ctx context.Context, r scaffold.Result) (string, error) {
	mode := "new folder"
	if r.InPlace {
		mode = "in-place; existing Git history preserved"
	}
	rows := []terminal.Row{{Label: "Module", Value: r.Module}, {Label: "Package", Value: r.Package}, {Label: "Family / delivery", Value: string(r.Family) + " / " + string(r.Delivery)}, {Label: "Components", Value: strings.Join(r.Components, ", ")}, {Label: "Complete source ownership", Value: strconv.FormatBool(r.AllowSourceOwnership)}, {Label: "Destination", Value: r.Output}, {Label: "Write mode", Value: mode}, {Label: "Files", Value: strconv.Itoa(len(r.Files))}, {Label: "Publishable", Value: strings.Join(r.PublishGroups, ", ")}, {Label: "Host services", Value: strings.Join(r.Native, ", ")}, {Label: "Database execution", Value: "NEVER performed by setup"}}
	if err := p.Summary("Validated package plan", rows); err != nil {
		return "", err
	}
	label := "Create this package"
	if r.InPlace {
		label = "Configure this checkout"
	}
	if p.previewOnly {
		label = "Finish preview — no files will be written"
	}
	return p.Select(ctx, "Review this plan", []terminal.Option{{Label: "Cancel — leave everything unchanged", Value: "cancel"}, {Label: "Edit package choices", Value: "edit"}, {Label: label, Value: "apply"}}, "cancel")
}
func (p *formPresenter) Invalid(ctx context.Context, cause error) error {
	if err := p.Line("Cannot apply this configuration: " + cause.Error()); err != nil {
		return err
	}
	retry, err := p.Confirm(ctx, "Edit your choices?", true)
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
		return p.Line("Preview complete. No files changed.")
	}
	if err := p.Summary("Package created", []terminal.Row{{Label: "Module", Value: r.Module}, {Label: "Folder", Value: r.Output}, {Label: "Next", Value: "Review README.md and run the documented verification command."}}); err != nil {
		return err
	}
	return nil
}
