package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/gorazana/package-skeleton/internal/terminal"
)

// Publish uses the native Goravel resource groups, package-source lookup and
// registration modifiers, adding a checked transaction and ownership ledger.
// Direct vendor:publish remains available, but does not provide this provenance.
type Publish struct {
	signature      string
	host           installation.Host
	artisan        console.Artisan
	withMigrations bool
}

func NewPublish(signature string, host installation.Host, artisan console.Artisan, withMigrations bool) *Publish {
	return &Publish{signature: signature, host: host, artisan: artisan, withMigrations: withMigrations}
}
func (c *Publish) Signature() string { return c.signature }
func (*Publish) Description() string {
	return "Preview and safely publish package resources using native Goravel integration"
}
func (*Publish) Extend() command.Extend {
	return command.Extend{Flags: []command.Flag{
		&command.StringFlag{Name: "tag", Value: "config", Usage: "config, provider, stubs, migrations or all"},
		&command.BoolFlag{Name: "force", Usage: "Explicitly overwrite selected application files"},
		&command.BoolFlag{Name: "update", Usage: "Update tracked unmodified resources; abort on user edits"},
		&command.BoolFlag{Name: "dry-run", Usage: "Validate and preview without changing application files"},
		&command.BoolFlag{Name: "interactive", Usage: "Choose resources with a keyboard-driven setup wizard"},
		&command.BoolFlag{Name: "yes", Usage: "Use explicit flags without asking questions"},
		&command.BoolFlag{Name: "json", Usage: "Emit a machine-readable result without terminal controls"},
		&command.StringFlag{Name: "ui", Value: "auto", Usage: "auto, rich or plain terminal presentation"},
		&command.BoolFlag{Name: "accessible", Usage: "Line-oriented accessible prompts"},
		&command.BoolFlag{Name: "no-color", Usage: "Disable colours, retaining keyboard navigation"},
		&command.BoolFlag{Name: "recover", Usage: "Recover an interrupted transaction without overwriting later edits"},
	}}
}
func (c *Publish) Handle(ctx console.Context) error {
	input, output := commandStreams(ctx)
	machine := ctx.OptionBool("json")
	if ctx.OptionBool("interactive") && (machine || ctx.OptionBool("yes")) {
		return errors.New("--interactive cannot be combined with --json or --yes")
	}
	if ctx.OptionBool("force") && ctx.OptionBool("update") {
		return errors.New("choose --update or --force, not both")
	}
	if ctx.OptionBool("recover") {
		if ctx.OptionBool("dry-run") {
			return errors.New("recovery is an explicit write operation; --dry-run is not supported")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := c.host.Recover(); err != nil {
			return err
		}
		if machine {
			return json.NewEncoder(output).Encode(map[string]bool{"recovered": true})
		}
		ctx.Success("Package recovery completed. User changes were preserved.")
		return nil
	}
	tags, err := publicationTags(ctx.Option("tag"), c.withMigrations)
	if err != nil {
		return err
	}
	environment := terminal.Detect(input, output, ctx.OptionBool("accessible"))
	environment.NoColor = environment.NoColor || ctx.OptionBool("no-color")
	interactive := ctx.OptionBool("interactive") || (!machine && !ctx.OptionBool("yes") && environment.InputTTY && environment.OutputTTY && !environment.CI)
	if ctx.OptionBool("interactive") && environment.CI {
		return errors.New("interactive publishing is unavailable in CI; use explicit flags with --yes")
	}
	policy, err := terminal.Resolve(ctx.Option("ui"), environment)
	if err != nil {
		return err
	}
	ui := terminal.New(input, output, policy)
	if interactive {
		if err := ui.Banner(strings.ToUpper(metadata.Name)+" · Copy package files into your app",
			"Copied files belong to your app: edit them freely; package updates never overwrite your edits.",
			"You will see exactly what changes before anything is written."); err != nil {
			return err
		}
		help := map[string]string{
			"config":     "settings you can change, such as names, limits and switches",
			"provider":   "advanced: change how the package starts up",
			"stubs":      "text templates the package uses for its messages",
			"migrations": "database table definitions (copied only; never run)",
		}
		choices := []terminal.Option{}
		for _, group := range []string{"config", "provider", "stubs", "migrations"} {
			if metadata.CanPublish(group) {
				choices = append(choices, terminal.Option{Label: group, Value: group, Help: help[group]})
			}
		}
		tags, err = ui.WithHint("Tick the files you want to customise. If unsure, start with config.").MultiSelect(ctx, "Which files should be copied?", choices, tags)
		if errors.Is(err, terminal.ErrCancelled) {
			ctx.Comment("Cancelled. No files changed.")
			return nil
		}
		if err != nil {
			return err
		}
		if len(tags) == 0 {
			ctx.Comment("No resources selected. No files changed.")
			return nil
		}
	}
	options := installation.PublicationOptions{Tags: tags, Force: ctx.OptionBool("force"), Update: ctx.OptionBool("update"), WithMigrations: c.withMigrations}
	plan, err := c.host.PreparePublication(options)
	if err != nil {
		return err
	}
	if interactive {
		rows := make([]terminal.Row, 0, len(plan.Decisions)+2)
		for _, decision := range plan.Decisions {
			rows = append(rows, terminal.Row{Label: string(decision.Action), Value: decision.Resource.Target})
		}
		rows = append(rows, terminal.Row{Label: "Database", Value: "No database statements will be executed."})
		if options.Force {
			rows = append(rows, terminal.Row{Label: "WARNING", Value: "Explicit --force may replace selected application edits."})
		}
		if err := ui.Summary("What will happen (create = new file, preserve = your file is kept)", rows); err != nil {
			return err
		}
		if !ctx.OptionBool("dry-run") {
			confirmed, err := ui.Confirm(ctx, "Copy these files now?", false)
			if errors.Is(err, terminal.ErrCancelled) {
				ctx.Comment("Cancelled. No files changed.")
				return nil
			}
			if err != nil {
				return err
			}
			if !confirmed {
				ctx.Comment("Cancelled. No files changed.")
				return nil
			}
		}
	}
	applied := !ctx.OptionBool("dry-run")
	if applied {
		if err := plan.Apply(ctx); err != nil {
			return err
		}
	}
	if machine {
		return json.NewEncoder(output).Encode(struct {
			Applied bool                         `json:"applied"`
			Plan    installation.PublicationPlan `json:"plan"`
		}{applied, plan})
	}
	if !applied {
		for _, decision := range plan.Decisions {
			ctx.Line(string(decision.Action) + ": " + terminal.SafeText(decision.Resource.Target))
		}
		ctx.Success("Publication preview complete. No application files changed.")
	} else {
		ctx.Success("Files copied and the package registered. Rebuild your app (go build) to load Go changes. No migrations were executed.")
	}
	return nil
}
func commandStreams(ctx console.Context) (io.Reader, io.Writer) {
	var input io.Reader = os.Stdin
	var output io.Writer = os.Stdout
	if instance := ctx.Instance(); instance != nil {
		if instance.Reader != nil {
			input = instance.Reader
		}
		if instance.Writer != nil {
			output = instance.Writer
		}
	}
	return input, output
}
func publicationTags(tag string, withMigrations bool) ([]string, error) {
	tag = strings.TrimPrefix(tag, metadata.Name+"-")
	if tag == "" {
		tag = "config"
	}
	if tag == "all" {
		tags := []string{"config", "provider", "stubs"}
		if withMigrations {
			tags = append(tags, "migrations")
		}
		available := make([]string, 0, len(tags))
		for _, tag := range tags {
			if metadata.CanPublish(tag) {
				available = append(available, tag)
			}
		}
		if len(available) == 0 {
			return nil, fmt.Errorf("no publishable resource groups enabled for this package")
		}
		return available, nil
	}
	switch tag {
	case "config", "provider", "stubs", "migrations":
		return []string{tag}, nil
	default:
		return nil, fmt.Errorf("unknown resource tag %q; choose config, provider, stubs, migrations or all", tag)
	}
}
