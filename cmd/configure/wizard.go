package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

var (
	ownerName      = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9-]*$")
	repositoryName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]*$")
)

const (
	ownerRequirements      = "GitHub username or organization must use 1 to 39 letters or digits, with single hyphens between them."
	repositoryRequirements = "Repository name must use 1 to 100 letters, digits, dots, hyphens, or underscores, starting with a letter or digit and without a trailing dot."
)

type identityInput struct {
	owner, repository string
	customModule      bool
}

type answers struct {
	identityInput
	options                       scaffold.Options
	packageDerived, outputDerived bool
}

func runWizard(ctx context.Context, source string, options scaffold.Options, identity identityInput, stdin io.Reader, stdout io.Writer, colors bool) error {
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
	d := dialogue{ctx: ctx, input: bufio.NewReader(stdin), output: stdout, colors: colors}
	if identity.repository == "" {
		identity.repository = initialRepository(source, options)
	}
	state := answers{
		identityInput: identity, options: options,
		packageDerived: options.Package == "", outputDerived: options.Output == "",
	}
	if _, err := fmt.Fprintln(stdout, "\n"+emphasize("Configure a Goravel package", "1;36", colors)+"\nEnter keeps defaults in [brackets]; :cancel stops setup.\nReview before writing.\n"); err != nil {
		return err
	}
	for {
		if err := d.askOptions(&state); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return errInterrupted
		}
		preview := state.options
		preview.DryRun = true
		result, err := scaffold.Generate(source, preview)
		if err != nil {
			if _, writeErr := fmt.Fprintf(stdout, "\n%s\nUpdate the answers below, or type :cancel to stop.\n\n", emphasize("Cannot use these answers: "+err.Error(), "31", colors)); writeErr != nil {
				return writeErr
			}
			continue
		}
		if err := d.summary(result); err != nil {
			return err
		}
		action, err := d.action(options.DryRun, options.InPlace)
		if err != nil {
			return err
		}
		if action == "edit" {
			continue
		}
		if action == "cancel" {
			return errCancelled
		}
		if err := ctx.Err(); err != nil {
			return errInterrupted
		}
		if options.DryRun {
			if _, err := fmt.Fprintf(stdout, "\n%s\nPlanned folder: %s\nFiles to write:\n", emphasize("Dry run complete; no files were changed.", "32", colors), result.Output); err != nil {
				return err
			}
			for _, file := range result.Files {
				if _, err := fmt.Fprintf(stdout, "  %s\n", file); err != nil {
					return err
				}
			}
			if len(result.Removed) != 0 {
				if _, err := fmt.Fprintln(stdout, "Template paths to remove:"); err != nil {
					return err
				}
				for _, file := range result.Removed {
					if _, err := fmt.Fprintf(stdout, "  %s\n", file); err != nil {
						return err
					}
				}
			}
			return nil
		}
		result, err = scaffold.Generate(source, state.options)
		if err != nil {
			return err
		}
		verb := "Created"
		if result.InPlace {
			verb = "Configured"
		}
		// A path is prose, never an interpolated shell command: valid paths may
		// contain spaces, quotes, or shell metacharacters.
		_, err = fmt.Fprintf(stdout, "\n%s\n  Module: %s\n  Folder: %s\n\nReview README.md, then start the workbench from that folder:\n  go run -C workbench ./cmd/workbench serve\n", emphasize(verb+" package", "32", colors), result.Module, result.Output)
		return err
	}
}

func (d dialogue) askOptions(state *answers) error {
	options := &state.options
	if state.customModule {
		module, err := d.ask("Go module path", options.Module)
		if err != nil {
			return err
		}
		options.Module = module
		state.repository = moduleRepository(module)
	} else {
		for {
			owner, err := d.ask("GitHub username or organization", state.owner)
			if err != nil {
				return err
			}
			if err := validateOwner(owner); err != nil {
				if _, writeErr := fmt.Fprintln(d.output, emphasize(err.Error(), "31", d.colors)); writeErr != nil {
					return writeErr
				}
				continue
			}
			state.owner = owner
			break
		}
		for {
			repository, err := d.ask("Repository name", state.repository)
			if err != nil {
				return err
			}
			if validRepository(repository) {
				state.repository = repository
				break
			}
			if _, err := fmt.Fprintln(d.output, emphasize(repositoryRequirements, "31", d.colors)); err != nil {
				return err
			}
		}
		options.Module = githubModule(state.owner, state.repository)
	}
	if state.packageDerived {
		options.Package = suggestedPackage(state.repository)
	}
	if !options.InPlace && state.outputDerived {
		options.Output = "../" + state.repository
	}
	type question struct {
		label   string
		value   *string
		derived *bool
	}
	questions := []question{
		{"Go package identifier", &options.Package, &state.packageDerived},
	}
	if !options.InPlace {
		questions = append(questions, question{"Output directory", &options.Output, &state.outputDerived})
	}
	questions = append(questions,
		question{"Description", &options.Description, nil},
		question{"Author", &options.Author, nil},
	)
	for _, question := range questions {
		value, err := d.ask(question.label, *question.value)
		if err != nil {
			return err
		}
		if question.derived != nil && value != *question.value {
			*question.derived = false
		}
		*question.value = value
	}
	if options.Profile.Family != "" || options.Profile.Delivery != "" {
		familyDefault := string(options.Profile.Family)
		if familyDefault == "" {
			familyDefault = "framework"
		}
		family, err := d.ask("Package family (library/framework/api/admin/domain/adapter/tool)", familyDefault)
		if err != nil {
			return err
		}
		options.Profile.Family = scaffold.PackageFamily(strings.ToLower(strings.TrimSpace(family)))
		deliveryDefault := string(options.Profile.Delivery)
		if deliveryDefault == "" {
			deliveryDefault = "hybrid"
		}
		delivery, err := d.ask("Delivery (embedded/hybrid/application-owned)", deliveryDefault)
		if err != nil {
			return err
		}
		options.Profile.Delivery = scaffold.DeliveryMode(strings.ToLower(strings.TrimSpace(delivery)))
	}
	if !options.NoExample {
		value, err := d.askMigrations(options.WithMigrations)
		if err != nil {
			return err
		}
		options.WithMigrations = value
	}
	return nil
}

func (d dialogue) askMigrations(suggestion bool) (bool, error) {
	label := "y/N"
	if suggestion {
		label = "Y/n"
	}
	for {
		value, err := d.ask("Enable example migrations by default?", label)
		if err != nil {
			return false, err
		}
		if value == label {
			return suggestion, nil
		}
		switch strings.ToLower(value) {
		case "yes", "y":
			return true, nil
		case "no", "n":
			return false, nil
		}
		if _, err := fmt.Fprintln(d.output, "Please answer yes or no."); err != nil {
			return false, err
		}
	}
}

func (d dialogue) summary(result scaffold.Result) error {
	mode := "create a copy"
	if result.InPlace {
		mode = "configure in place; folder name stays unchanged"
	}
	migrations := "disabled by default; setup runs none"
	if result.WithMigrations {
		migrations = "enabled by default; runs with app migrations (setup runs none)"
	}
	facade := scaffold.FacadeName(result.Package)
	api := "  Facade: facades." + facade + "()\n"
	if !result.WithExample {
		api = "  Example domain: omitted; native foundation only\n"
	}
	if _, err := fmt.Fprintf(d.output, "\n%s\n  Module: %s\n  Go package: %s\n  Provider: %s.ServiceProvider\n%s  Folder: %s\n  Mode: %s\n  Description: %s\n  Author: %s\n  Migrations: %s\n  Family: %s\n  Delivery: %s\n  Files to write: %d\n", emphasize("Package summary (validated)", "1;36", d.colors), result.Module, result.Package, result.Package, api, result.Output, mode, result.Description, result.Author, migrations, result.Family, result.Delivery, len(result.Files)); err != nil {
		return err
	}
	if result.InPlace {
		if _, err := fmt.Fprintf(d.output, "  Template paths to remove: %d\n", len(result.Removed)); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(d.output)
	return err
}

func (d dialogue) action(dryRun, inPlace bool) (string, error) {
	verb := "configure"
	if dryRun {
		verb = "preview"
	}
	if _, err := fmt.Fprintf(d.output, "y %s / n cancel / e edit\n", verb); err != nil {
		return "", err
	}
	for {
		choice, err := d.ask("Apply changes?", "y/N/e")
		if err != nil {
			return "", err
		}
		choice = strings.ToLower(choice)
		switch choice {
		case "y", "yes":
			return "apply", nil
		case "e", "edit":
			return "edit", nil
		case "n", "no", "cancel", "y/n/e":
			return "cancel", nil
		case "configure":
			if inPlace {
				return "apply", nil
			}
		case "create":
			if !inPlace {
				return "apply", nil
			}
		case "preview":
			if dryRun {
				return "apply", nil
			}
		}
		if _, err := fmt.Fprintf(d.output, "Please answer y (%s), n (cancel), or e (edit).\n", verb); err != nil {
			return "", err
		}
	}
}

func validRepository(name string) bool {
	return len(name) <= 100 && repositoryName.MatchString(name) && !strings.HasSuffix(name, ".")
}

func validateOwner(owner string) error {
	if owner == "" {
		return errors.New("GitHub username or organization is required.")
	}
	if len(owner) > 39 || !ownerName.MatchString(owner) || strings.HasSuffix(owner, "-") || strings.Contains(owner, "--") {
		return errors.New(ownerRequirements)
	}
	return nil
}

func githubModule(owner, repository string) string {
	return "github.com/" + owner + "/" + repository
}

func moduleRepository(module string) string {
	return scaffold.RepositoryName(module)
}

func initialRepository(source string, options scaffold.Options) string {
	var repository string
	switch {
	case options.Module != "":
		repository = moduleRepository(options.Module)
	case options.Output != "":
		repository = filepath.Base(options.Output)
	case options.Package != "":
		repository = "goravel-" + options.Package
	default:
		repository = filepath.Base(filepath.Clean(source))
	}
	if !validRepository(repository) || repository == "goravel-package-skeleton" {
		return "goravel-example"
	}
	return repository
}

func suggestedPackage(repository string) string {
	identifier := strings.TrimPrefix(strings.ToLower(repository), "goravel-")
	identifier = strings.NewReplacer("-", "_", ".", "_").Replace(identifier)
	identifier = strings.Trim(identifier, "_")
	if identifier == "" {
		return "example"
	}
	if identifier[0] < 'a' || identifier[0] > 'z' {
		identifier = "pkg_" + identifier
	}
	return identifier
}
