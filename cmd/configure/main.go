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

	"github.com/gorazana/package-skeleton/internal/scaffold"
	"github.com/gorazana/package-skeleton/internal/terminal"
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
	var identity identityInput
	var interactive, yes bool
	var accessible, noColor bool
	var terminalMode string
	var nativeContracts string
	var publishResources string
	var components string
	flags := flag.NewFlagSet("configure", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&terminalMode, "ui", "auto", "Terminal UI: auto, rich or plain")
	flags.BoolVar(&accessible, "accessible", false, "Use line-oriented prompts suitable for screen readers")
	flags.BoolVar(&noColor, "no-color", false, "Disable colour without disabling keyboard navigation")
	flags.StringVar(&identity.owner, "owner", "", "GitHub username or organization; prefill the wizard")
	flags.StringVar(&identity.repository, "name", "", "Repository name, for example goravel-example; prefill the wizard")
	flags.StringVar(&components, "components", "", "Optional business examples: http,database,commands or none; omitted uses the family preset")
	flags.StringVar(&publishResources, "publish", "", "Publishable Goravel resource groups: config,provider,stubs,migrations or none")
	flags.StringVar(&nativeContracts, "native", "", "Comma-separated host Goravel contract requirements (cache,log,auth,orm,queue,storage etc.)")
	flags.StringVar(&options.Module, "module", "", "Advanced: full Go module path, including a custom host or /v2 suffix; replaces --owner and --name")
	flags.StringVar(&options.Package, "package", "", "Lowercase Go package identifier (suggested from the repository name)")
	flags.StringVar(&options.Output, "output", "", "Create a copy in a new directory outside this source; its parent must exist")
	flags.StringVar(&options.Description, "description", "", "Package description (defaults from template.json)")
	flags.StringVar(&options.Author, "author", "", "Package author (defaults from template.json)")
	flags.StringVar((*string)(&options.Profile.Family), "family", "", "Package family: library, framework, api, admin, domain, adapter, tool")
	flags.StringVar((*string)(&options.Profile.Delivery), "delivery", "", "Package delivery: embedded, hybrid, application-owned")
	flags.BoolVar(&options.AllowSourceOwnership, "allow-source-ownership", false, "Allow consumers to adopt a complete editable local module (automatic with application-owned delivery)")
	flags.BoolVar(&options.WithMigrations, "with-migrations", false, "Enable the example migration by default; never run it automatically")
	flags.BoolVar(&options.DryRun, "dry-run", false, "Validate all files and print the planned result without writing")
	flags.BoolVar(&options.InPlace, "in-place", false, "Configure this folder and remove template-only files (default for the wizard and --yes)")
	flags.BoolVar(&interactive, "interactive", false, "Always ask questions, including with a complete legacy scripted command")
	flags.BoolVar(&yes, "yes", false, "Skip questions; requires --owner and --name, or --module; emit JSON")
	flags.Usage = func() {
		fmt.Fprintln(stdout, "Usage: go run ./cmd/configure [options]")
		fmt.Fprintln(stdout, "       go run ./cmd/configure --owner your-org --name goravel-example")
		fmt.Fprintln(stdout, "       go run ./cmd/configure --yes --owner your-org --name goravel-example")
		fmt.Fprintln(stdout, "       go run ./cmd/configure --yes --module example.com/team/goravel-example/v2")
		fmt.Fprintln(stdout, "Run from the template root. No arguments starts the in-place wizard; optional flags prefill editable answers.")
		fmt.Fprintln(stdout, "--yes emits JSON. Complete legacy --module + --package + --in-place/--output commands also emit JSON; --interactive opens the wizard.")
		fmt.Fprintln(stdout, "Copy destinations must be new. The command does not rename this folder, access the network, or modify Git.")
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
	if components != "" {
		options.ComponentsSelected = true
		var err error
		options.Components, err = scaffold.ParseComponents(components)
		if err != nil {
			fmt.Fprintln(stderr, "configure:", err)
			return 2
		}
	}
	if publishResources != "" {
		options.PublishSelected = true
		var parseErr error
		options.PublishGroups, parseErr = scaffold.ParsePublicationGroups(publishResources)
		if parseErr != nil {
			fmt.Fprintln(stderr, "configure:", parseErr)
			return 2
		}
	}
	if nativeContracts != "" {
		var parseErr error
		options.Native, parseErr = scaffold.ParseNativeContracts(nativeContracts)
		if parseErr != nil {
			fmt.Fprintln(stderr, "configure:", parseErr)
			return 2
		}
	}
	if terminalMode != "auto" && terminalMode != "rich" && terminalMode != "plain" {
		fmt.Fprintln(stderr, "configure: --ui must be auto, rich or plain")
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "configure: positional arguments are not supported; use --help")
		return 2
	}
	provided := map[string]bool{}
	flags.Visit(func(value *flag.Flag) { provided[value.Name] = true })
	options.SourceOwnershipSelected = provided["allow-source-ownership"]
	if options.InPlace && provided["output"] {
		fmt.Fprintln(stderr, "configure: --in-place and --output cannot be used together")
		return 2
	}
	if yes && interactive {
		fmt.Fprintln(stderr, "configure: --yes and --interactive cannot be used together")
		return 2
	}
	identity.customModule = provided["module"]
	if identity.customModule && (provided["owner"] || provided["name"]) {
		fmt.Fprintln(stderr, "configure: --module cannot be combined with --owner or --name; choose a full module path or a GitHub identity")
		return 2
	}
	if provided["owner"] {
		if err := validateOwner(identity.owner); err != nil {
			fmt.Fprintln(stderr, "configure: --owner:", err)
			return 2
		}
	}
	if provided["name"] && !validRepository(identity.repository) {
		fmt.Fprintln(stderr, "configure: --name:", repositoryRequirements)
		return 2
	}
	legacyScript := options.Module != "" && options.Package != "" &&
		(options.InPlace || provided["output"] && options.Output != "")
	if !provided["in-place"] && !provided["output"] {
		options.InPlace = true
	}
	if yes {
		if !identity.customModule && identity.owner != "" && identity.repository != "" {
			options.Module = githubModule(identity.owner, identity.repository)
		}
		if options.Module == "" {
			fmt.Fprintln(stderr, "configure: --yes requires --owner and --name, or --module; omit --yes to use the wizard")
			return 2
		}
		if options.Package == "" {
			repository := identity.repository
			if identity.customModule {
				repository = moduleRepository(options.Module)
			}
			options.Package = suggestedPackage(repository)
		}
	}
	if !yes && (interactive || !legacyScript) {
		environment := terminal.Detect(stdin, stdout, accessible)
		environment.NoColor = environment.NoColor || noColor
		policy, err := terminal.Resolve(terminalMode, environment)
		if err != nil {
			fmt.Fprintln(stderr, "configure:", err)
			return 2
		}
		colors := policy.Color
		if policy.Mode == terminal.Rich || accessible || provided["ui"] {
			err = runExperience(ctx, source, options, identity, stdin, stdout, policy)
		} else {
			err = runWizard(ctx, source, options, identity, stdin, stdout, false)
		}
		if err != nil {
			if errors.Is(err, errCancelled) || errors.Is(err, terminal.ErrCancelled) {
				fmt.Fprintln(stdout, err)
				return 0
			}
			fmt.Fprintln(stderr, emphasize("configure: "+err.Error(), "31", colors && characterDevice(stderr)))
			if errors.Is(err, errInterrupted) || errors.Is(err, context.Canceled) {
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
