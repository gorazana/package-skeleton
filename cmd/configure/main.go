// Command configure initializes this template in place or creates a package copy.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/elcomware/goravel-package-skeleton/internal/scaffold"
)

func main() {
	source, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "configure:", err)
		os.Exit(1)
	}
	os.Exit(run(os.Args[1:], source, os.Stdout, os.Stderr))
}

func run(args []string, source string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return runWithContext(ctx, args, source, os.Stdin, stdout, stderr)
}

func runWithInput(args []string, source string, stdin io.Reader, stdout, stderr io.Writer) int {
	return runWithContext(context.Background(), args, source, stdin, stdout, stderr)
}

func runWithContext(ctx context.Context, args []string, source string, stdin io.Reader, stdout, stderr io.Writer) int {
	var options scaffold.Options
	var interactive bool
	flags := flag.NewFlagSet("configure", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&options.Module, "module", "", "Required Go module path, for example github.com/acme/parcel")
	flags.StringVar(&options.Package, "package", "", "Required lowercase Go package identifier, for example parcel")
	flags.StringVar(&options.Output, "output", "", "Create a copy in a new directory outside this source; its parent must exist")
	flags.StringVar(&options.Description, "description", "", "Package description (defaults from template.json)")
	flags.StringVar(&options.Author, "author", "", "Package author (defaults from template.json)")
	flags.BoolVar(&options.WithMigrations, "with-migrations", false, "Enable the example migration by default; never run it automatically")
	flags.BoolVar(&options.DryRun, "dry-run", false, "Validate all files and print the planned result without writing")
	flags.BoolVar(&options.InPlace, "in-place", false, "Configure this clone and remove template-only files (required for scripted in-place use)")
	flags.BoolVar(&interactive, "interactive", false, "Ask questions, using supplied flags as editable suggestions")
	flags.Usage = func() {
		fmt.Fprintln(stdout, "Usage: go run ./cmd/configure")
		fmt.Fprintln(stdout, "       go run ./cmd/configure --interactive [--output ../parcel] [options]")
		fmt.Fprintln(stdout, "       go run ./cmd/configure --in-place --module github.com/acme/parcel --package parcel [options]")
		fmt.Fprintln(stdout, "       go run ./cmd/configure --output ../parcel --module github.com/acme/parcel --package parcel [options]")
		fmt.Fprintln(stdout, "Run from the skeleton repository root. No arguments starts the in-place wizard.")
		fmt.Fprintln(stdout, "Flag-only commands emit JSON. Copy destinations must be new; symlinks are refused.")
		fmt.Fprintln(stdout, "The command does not install dependencies, run tests, or modify Git.")
		flags.SetOutput(stdout)
		flags.PrintDefaults()
		flags.SetOutput(stderr)
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "configure: positional arguments are not supported; use --help")
		return 2
	}
	provided := map[string]bool{}
	flags.Visit(func(value *flag.Flag) { provided[value.Name] = true })
	if options.InPlace && provided["output"] {
		fmt.Fprintln(stderr, "configure: --in-place and --output cannot be used together")
		return 2
	}
	if len(args) == 0 || interactive {
		if !provided["in-place"] && !provided["output"] {
			options.InPlace = true
		}
		colors := interactiveColors(stdin, stdout)
		if err := runWizard(ctx, source, options, stdin, stdout, colors); err != nil {
			if errors.Is(err, errCancelled) {
				fmt.Fprintln(stdout, err)
				return 0
			}
			fmt.Fprintln(stderr, emphasize("configure: "+err.Error(), "31", colors && characterDevice(stderr)))
			if errors.Is(err, errInterrupted) {
				return 130
			}
			return 1
		}
		return 0
	}
	if ctx.Err() != nil {
		fmt.Fprintln(stderr, "configure:", errInterrupted)
		return 130
	}
	result, err := scaffold.Generate(source, options)
	if err != nil {
		fmt.Fprintln(stderr, "configure:", err)
		return 1
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(stderr, "configure: write result:", err)
		return 1
	}
	return 0
}
