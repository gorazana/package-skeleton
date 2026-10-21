package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/elcomware/goravel-package-skeleton/internal/scaffold"
)

var repositoryName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]*$")

type answers struct {
	repository                                   string
	options                                      scaffold.Options
	moduleDerived, packageDerived, outputDerived bool
}

func runWizard(ctx context.Context, source string, options scaffold.Options, stdin io.Reader, stdout io.Writer, colors bool) error {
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
	state := answers{
		repository: initialRepository(source, options), options: options,
		moduleDerived: options.Module == "", packageDerived: options.Package == "", outputDerived: options.Output == "",
	}
	if _, err := fmt.Fprintln(stdout, emphasize("Configure a Goravel package", "1;36", colors)+"\nPress Enter to accept a suggestion, or type :cancel to stop.\nReplace your-org with your GitHub user or organization."); err != nil {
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
		if err := d.summary(state.repository, result); err != nil {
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
		_, err = fmt.Fprintf(stdout, "\n%s\n%s\n\nNext steps: open that folder and review README.md. Start the workbench with:\n  go run ./cmd/workbench serve\n", emphasize(verb+" package at", "32", colors), result.Output)
		return err
	}
}

func (d dialogue) askOptions(state *answers) error {
	for {
		repository, err := d.ask("Repository name", state.repository)
		if err != nil {
			return err
		}
		if validRepository(repository) {
			state.repository = repository
			break
		}
		if _, err := fmt.Fprintln(d.output, emphasize("Repository name must be one name starting with a letter or digit, using letters, digits, dots, hyphens, or underscores, without a trailing dot.", "31", d.colors)); err != nil {
			return err
		}
	}
	options := &state.options
	if state.moduleDerived {
		options.Module = "github.com/your-org/" + state.repository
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
		{"Go module path", &options.Module, &state.moduleDerived},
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
	value, err := d.askMigrations(options.WithMigrations)
	if err != nil {
		return err
	}
	options.WithMigrations = value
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

func (d dialogue) summary(repository string, result scaffold.Result) error {
	mode := "Create a new copy"
	if result.InPlace {
		mode = "Configure this folder in place (folder name stays unchanged)"
	}
	migrations := "disabled by default; optional example remains publishable"
	if result.WithMigrations {
		migrations = "enabled by default; never run automatically"
	}
	if _, err := fmt.Fprintf(d.output, "\n%s\n  Mode: %s\n  Repository: %s\n  Module: %s\n  Go package: %s\n  Provider: %s\n  Folder: %s\n  Description: %s\n  Author: %s\n  Migrations: %s\n  Files to write: %d\n", emphasize("Package summary (validated)", "1;36", d.colors), mode, repository, result.Module, result.Package, result.Provider, result.Output, result.Description, result.Author, migrations, len(result.Files)); err != nil {
		return err
	}
	if result.InPlace {
		if _, err := fmt.Fprintf(d.output, "  Template paths to remove: %d\n", len(result.Removed)); err != nil {
			return err
		}
		for _, file := range result.Removed {
			if _, err := fmt.Fprintf(d.output, "    %s\n", file); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintln(d.output)
	return err
}

func (d dialogue) action(dryRun, inPlace bool) (string, error) {
	label, verb := "Create, edit, or cancel", "create"
	if inPlace {
		label, verb = "Configure, edit, or cancel", "configure"
	}
	if dryRun {
		label, verb = "Preview, edit, or cancel", "preview"
	}
	for {
		choice, err := d.ask(label, "cancel")
		if err != nil {
			return "", err
		}
		choice = strings.ToLower(choice)
		if choice == verb || choice == "edit" || choice == "cancel" {
			return choice, nil
		}
		if _, err := fmt.Fprintf(d.output, "Please type %s, edit, or cancel.\n", verb); err != nil {
			return "", err
		}
	}
}

func validRepository(name string) bool {
	return repositoryName.MatchString(name) && !strings.HasSuffix(name, ".")
}

func initialRepository(source string, options scaffold.Options) string {
	var repository string
	switch {
	case options.Module != "":
		repository = path.Base(options.Module)
		if strings.HasPrefix(repository, "v") {
			if major, err := strconv.Atoi(repository[1:]); err == nil && major >= 2 {
				repository = path.Base(path.Dir(options.Module))
			}
		}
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
