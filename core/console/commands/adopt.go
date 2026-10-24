package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/gorazana/package-skeleton/internal/terminal"
)

// Adopt hands maintenance of the complete implementation to the application.
// This is a source-development operation, never something performed at boot.
type Adopt struct {
	signature string
	host      installation.Host
}

func NewAdopt(signature string, host installation.Host) *Adopt { return &Adopt{signature, host} }
func (c *Adopt) Signature() string                             { return c.signature }
func (*Adopt) Description() string {
	return "Adopt this package as editable application-owned source in a local Go module"
}
func (*Adopt) Extend() command.Extend {
	return command.Extend{Flags: []command.Flag{
		&command.StringFlag{Name: "path", Usage: "New application-relative module directory (default modules/<package>)"},
		&command.BoolFlag{Name: "dry-run", Usage: "Preview source ownership without writing files"},
		&command.BoolFlag{Name: "yes", Usage: "Explicitly accept ownership without interactive confirmation"},
		&command.BoolFlag{Name: "json", Usage: "Emit a machine-readable plan or result"},
		&command.StringFlag{Name: "ui", Value: "auto", Usage: "auto, rich or plain terminal presentation"},
		&command.BoolFlag{Name: "accessible", Usage: "Accessible line-oriented prompts"},
		&command.BoolFlag{Name: "no-color", Usage: "Disable terminal colours"},
	}}
}
func (c *Adopt) Handle(ctx console.Context) error {
	if !metadata.AllowSourceOwnership {
		return errors.New("complete source ownership was not enabled by this package author")
	}
	input, output := commandStreams(ctx)
	environment := terminal.Detect(input, output, ctx.OptionBool("accessible"))
	environment.NoColor = environment.NoColor || ctx.OptionBool("no-color")
	policy, err := terminal.Resolve(ctx.Option("ui"), environment)
	if err != nil {
		return err
	}
	plan, err := c.host.PrepareAdoption(installation.AdoptionOptions{Target: ctx.Option("path")})
	if err != nil {
		return err
	}
	machine := ctx.OptionBool("json")
	preview := ctx.OptionBool("dry-run")
	if !preview && !ctx.OptionBool("yes") && !plan.AlreadyOwned {
		if machine || !environment.InputTTY || !environment.OutputTTY || environment.CI {
			return errors.New("source ownership requires interactive confirmation or --yes; use --dry-run --json to inspect first")
		}
		ui := terminal.New(input, output, policy)
		if err := ui.Summary("Application-owned source", []terminal.Row{{Label: "Module", Value: plan.Module}, {Label: "Destination", Value: plan.Target}, {Label: "Files", Value: strconv.Itoa(len(plan.Files))}, {Label: "Updates", Value: "Package upgrades will not overwrite this local copy."}, {Label: "Responsibility", Value: "Your app now maintains this code and its tests."}, {Label: "License", Value: "The existing package licence is retained."}}); err != nil {
			return err
		}
		yes, err := ui.WithHint("Your app will then own and maintain this code; package updates will no longer change it. Choose No if unsure.").Confirm(ctx, "Copy the full package source into your app now?", false)
		if errors.Is(err, terminal.ErrCancelled) || err == nil && !yes {
			ctx.Comment("Cancelled. No source files changed.")
			return nil
		}
		if err != nil {
			return err
		}
	}
	if !preview {
		if err := plan.Apply(ctx); err != nil {
			return err
		}
	}
	if machine {
		return json.NewEncoder(output).Encode(struct {
			Applied bool                      `json:"applied"`
			Plan    installation.AdoptionPlan `json:"plan"`
		}{!preview, plan})
	}
	if preview {
		ctx.Success(fmt.Sprintf("Ownership preview: %d source files in %s. No files changed.", len(plan.Files), terminal.SafeText(plan.Target)))
	} else if plan.AlreadyOwned {
		ctx.Success("Source is already application-owned. No files overwritten.")
	} else {
		ctx.Success("Source adopted. Rebuild and test the application; future upgrades require your review.")
	}
	return nil
}
