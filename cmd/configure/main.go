// Command configure creates a new Goravel package from this template.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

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
	var options scaffold.Options
	flags := flag.NewFlagSet("configure", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&options.Module, "module", "", "Required Go module path, for example github.com/acme/parcel")
	flags.StringVar(&options.Package, "package", "", "Required lowercase Go package identifier, for example parcel")
	flags.StringVar(&options.Output, "output", "", "Required new directory outside this source; its parent must exist")
	flags.StringVar(&options.Description, "description", "", "Package description (defaults from template.json)")
	flags.StringVar(&options.Author, "author", "", "Package author (defaults from template.json)")
	flags.BoolVar(&options.WithMigrations, "with-migrations", false, "Enable the bundled example migration; never run it automatically")
	flags.BoolVar(&options.DryRun, "dry-run", false, "Validate all files and print the planned result without writing")
	flags.Usage = func() {
		fmt.Fprintln(stdout, "Usage: go run ./cmd/configure --module github.com/acme/parcel --package parcel --output ../parcel [options]")
		fmt.Fprintln(stdout, "Run from the skeleton repository root. Existing destinations and symlinks are refused.")
		fmt.Fprintln(stdout, "The command emits JSON and does not install dependencies, run tests, or modify Git.")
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
