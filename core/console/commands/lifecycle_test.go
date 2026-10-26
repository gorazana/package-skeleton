package commands

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
	"github.com/goravel/framework/packages"
	"github.com/goravel/framework/support"
	"github.com/urfave/cli/v3"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

// commandContext is a console.Context double with scripted input. Messages are
// recorded by kind so tests assert what the operator was told.
type commandContext struct {
	console.Context
	base     context.Context
	flags    map[string]bool
	values   map[string]string
	input    *strings.Reader
	output   strings.Builder
	messages []string
}

func newCommandContext(input string, flags map[string]bool, values map[string]string) *commandContext {
	if values == nil {
		values = map[string]string{}
	}
	if _, ok := values["ui"]; !ok {
		values["ui"] = "auto"
	}
	return &commandContext{base: context.Background(), flags: flags, values: values, input: strings.NewReader(input)}
}

func (c *commandContext) Err() error                  { return c.base.Err() }
func (c *commandContext) Done() <-chan struct{}       { return c.base.Done() }
func (c *commandContext) Option(name string) string   { return c.values[name] }
func (c *commandContext) OptionBool(name string) bool { return c.flags[name] }
func (c *commandContext) Success(message string) {
	c.messages = append(c.messages, "success: "+message)
}
func (c *commandContext) Comment(message string) {
	c.messages = append(c.messages, "comment: "+message)
}
func (c *commandContext) Line(message string) { c.messages = append(c.messages, "line: "+message) }
func (c *commandContext) Instance() *cli.Command {
	return &cli.Command{Reader: c.input, Writer: &c.output}
}
func (c *commandContext) said(text string) bool {
	return strings.Contains(strings.Join(c.messages, "\n"), text)
}

const modernApp = `package bootstrap
import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/foundation"
)
func Boot() contractsfoundation.Application {
	return foundation.Setup().WithProviders(Providers).Start()
}
`

const modernProviders = `package bootstrap
import "github.com/goravel/framework/contracts/foundation"
func Providers() []foundation.ServiceProvider {
	return []foundation.ServiceProvider{}
}
`

// hostApplication creates a temporary native Goravel source tree. Commands run
// against real files, the real package resources and native setup modifiers.
func hostApplication(t *testing.T) (installation.Host, string) {
	t.Helper()
	t.Setenv("CI", "")
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	previous := support.RelativePath
	support.RelativePath = root
	t.Cleanup(func() { support.RelativePath = previous })
	for name, text := range map[string]string{
		"go.mod":                 "module example.com/host\n\ngo 1.25.0\n",
		"bootstrap/app.go":       modernApp,
		"bootstrap/providers.go": modernProviders,
	} {
		writeFile(t, filepath.Join(root, name), text)
	}
	host, err := installation.New(packages.Paths("example.com/host"), "stubs/"+metadata.Name)
	if err != nil {
		t.Fatal(err)
	}
	return host, root
}

func writeFile(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// publishableTag selects a resource group this generated profile exposes.
func publishableTag(t *testing.T) (string, func(installation.Host) string) {
	t.Helper()
	switch {
	case metadata.PublishConfig:
		return "config", func(h installation.Host) string { return h.ConfigFile }
	case metadata.PublishStubs && len(metadata.Stubs) > 0:
		return "stubs", func(h installation.Host) string {
			return filepath.Join(h.StubDirectory, filepath.FromSlash(metadata.Stubs[0]))
		}
	case metadata.PublishProvider:
		return "provider", func(h installation.Host) string { return h.ProviderFile }
	}
	t.Skip("this package profile publishes no resources")
	return "", nil
}

func exists(name string) bool { _, err := os.Stat(name); return err == nil }

func TestPublishPreviewsThenAppliesAndPreservesEdits(t *testing.T) {
	host, _ := hostApplication(t)
	tag, target := publishableTag(t)
	command := NewPublish("demo:publish", host, nil, false)

	preview := newCommandContext("", map[string]bool{"dry-run": true, "yes": true}, map[string]string{"tag": tag})
	if err := command.Handle(preview); err != nil {
		t.Fatal(err)
	}
	if exists(target(host)) || !preview.said("line: create: ") || !preview.said("No application files changed") {
		t.Fatalf("preview wrote files or did not explain the plan: %v", preview.messages)
	}

	apply := newCommandContext("", map[string]bool{"yes": true}, map[string]string{"tag": metadata.Name + "-" + tag})
	if err := command.Handle(apply); err != nil {
		t.Fatal(err)
	}
	if !exists(target(host)) || !apply.said("No migrations were executed") {
		t.Fatalf("apply: %v", apply.messages)
	}
	edited := "package config\n// application edit\n"
	writeFile(t, target(host), edited)
	again := newCommandContext("", map[string]bool{"yes": true, "json": true}, map[string]string{"tag": tag})
	if err := command.Handle(again); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Applied bool `json:"applied"`
		Plan    struct {
			Resources []struct {
				Action string `json:"action"`
			} `json:"resources"`
		} `json:"plan"`
	}
	if err := json.Unmarshal([]byte(again.output.String()), &result); err != nil || !result.Applied {
		t.Fatalf("machine output %q: %v", again.output.String(), err)
	}
	if data, _ := os.ReadFile(target(host)); string(data) != edited || result.Plan.Resources[0].Action != "preserve" {
		t.Fatalf("application edit not preserved: %q %+v", data, result.Plan)
	}
	if strings.Contains(again.output.String(), "\x1b") {
		t.Fatal("machine output contains terminal controls")
	}
}

func TestPublishInteractiveConfirmationAndCancellation(t *testing.T) {
	host, _ := hostApplication(t)
	tag, target := publishableTag(t)
	command := NewPublish("demo:publish", host, nil, false)
	plain := map[string]string{"tag": tag, "ui": "plain"}

	declined := newCommandContext("\nn\n", map[string]bool{"interactive": true}, plain)
	if err := command.Handle(declined); err != nil || exists(target(host)) || !declined.said("Cancelled. No files changed.") {
		t.Fatalf("declined: %v %v", err, declined.messages)
	}
	cancelled := newCommandContext(":cancel\n", map[string]bool{"interactive": true}, plain)
	if err := command.Handle(cancelled); err != nil || !cancelled.said("Cancelled") {
		t.Fatalf("cancelled selection: %v %v", err, cancelled.messages)
	}
	cancelledConfirm := newCommandContext("\n:cancel\n", map[string]bool{"interactive": true}, plain)
	if err := command.Handle(cancelledConfirm); err != nil || exists(target(host)) || !cancelledConfirm.said("Cancelled") {
		t.Fatalf("cancelled confirmation: %v %v", err, cancelledConfirm.messages)
	}
	none := newCommandContext("none\n", map[string]bool{"interactive": true}, plain)
	if err := command.Handle(none); err != nil || !none.said("No resources selected") {
		t.Fatalf("empty selection: %v %v", err, none.messages)
	}
	ended := newCommandContext("", map[string]bool{"interactive": true}, plain)
	if err := command.Handle(ended); err == nil {
		t.Fatal("end of input was treated as a selection")
	}
	forced := newCommandContext("\ny\n", map[string]bool{"interactive": true, "force": true}, plain)
	if err := command.Handle(forced); err != nil || !exists(target(host)) {
		t.Fatalf("confirmed: %v %v", err, forced.messages)
	}
	if !strings.Contains(forced.output.String(), "WARNING") || !strings.Contains(forced.output.String(), "No migrations will run.") {
		t.Fatalf("summary did not warn about --force: %q", forced.output.String())
	}
	previewOnly := newCommandContext("\n", map[string]bool{"interactive": true, "dry-run": true}, plain)
	if err := command.Handle(previewOnly); err != nil || !previewOnly.said("preview complete") && !previewOnly.said("Publication preview complete") {
		t.Fatalf("interactive preview: %v %v", err, previewOnly.messages)
	}
}

func TestPublishRefusesUnsafeEnvironmentsAndBadInput(t *testing.T) {
	host, _ := hostApplication(t)
	tag, _ := publishableTag(t)
	command := NewPublish("demo:publish", host, nil, false)
	t.Setenv("CI", "true")
	if err := command.Handle(newCommandContext("", map[string]bool{"interactive": true}, map[string]string{"tag": tag})); err == nil || !strings.Contains(err.Error(), "CI") {
		t.Fatalf("interactive CI: %v", err)
	}
	t.Setenv("CI", "")
	if err := command.Handle(newCommandContext("", map[string]bool{"yes": true}, map[string]string{"tag": "../etc"})); err == nil {
		t.Fatal("unknown tag accepted")
	}
	if err := command.Handle(newCommandContext("", map[string]bool{"yes": true}, map[string]string{"tag": tag, "ui": "fancy"})); err == nil {
		t.Fatal("unknown terminal mode accepted")
	}
	if err := command.Handle(newCommandContext("", map[string]bool{"yes": true}, map[string]string{"tag": tag, "ui": "rich"})); err == nil {
		t.Fatal("rich mode accepted without a terminal")
	}
	broken := installation.Host{}
	if err := NewPublish("demo:publish", broken, nil, false).Handle(newCommandContext("", map[string]bool{"yes": true}, map[string]string{"tag": tag})); err == nil {
		t.Fatal("publication without an application source root was accepted")
	}
}

func TestPublishRecoveryAndCancellation(t *testing.T) {
	host, root := hostApplication(t)
	command := NewPublish("demo:publish", host, nil, false)
	recovered := newCommandContext("", map[string]bool{"recover": true}, nil)
	if err := command.Handle(recovered); err != nil || !recovered.said("recovery completed") {
		t.Fatalf("recover: %v %v", err, recovered.messages)
	}
	machine := newCommandContext("", map[string]bool{"recover": true, "json": true}, nil)
	if err := command.Handle(machine); err != nil || strings.TrimSpace(machine.output.String()) != `{"recovered":true}` {
		t.Fatalf("recover json: %v %q", err, machine.output.String())
	}
	cancelled := newCommandContext("", map[string]bool{"recover": true}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cancelled.base = ctx
	if err := command.Handle(cancelled); err == nil {
		t.Fatal("cancelled recovery ran")
	}
	writeFile(t, filepath.Join(root, ".gorazana", "transaction.json"), "{not json")
	if err := command.Handle(newCommandContext("", map[string]bool{"recover": true}, nil)); err == nil {
		t.Fatal("corrupt journal reported as recovered")
	}
}

func TestAdoptRequiresExplicitConsentAndHonoursPreview(t *testing.T) {
	host, root := hostApplication(t)
	command := NewAdopt("demo:adopt", host)
	if command.Signature() != "demo:adopt" || command.Description() == "" || len(command.Extend().Flags) == 0 {
		t.Fatal("command metadata missing")
	}
	err := command.Handle(newCommandContext("", map[string]bool{"dry-run": true}, nil))
	if !metadata.AllowSourceOwnership {
		if err == nil || !strings.Contains(err.Error(), "not enabled") {
			t.Fatalf("disabled ownership: %v", err)
		}
		return
	}
	// The host has not installed the package module, so adoption is refused.
	if err == nil || !strings.Contains(err.Error(), "package:install") {
		t.Fatalf("adoption without a module requirement: %v", err)
	}
	if err := command.Handle(newCommandContext("", nil, map[string]string{"ui": "fancy"})); err == nil {
		t.Fatal("unknown terminal mode accepted")
	}
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/host\n\ngo 1.25.0\n\nrequire "+metadata.Module+" v0.0.0\n")
	source := t.TempDir()
	writeFile(t, filepath.Join(source, "go.mod"), "module "+metadata.Module+"\n\ngo 1.25.0\n")
	writeFile(t, filepath.Join(source, "package.go"), "package "+metadata.Name+"\n")
	// Plan with an explicit source: the command path uses Go's module lookup,
	// which must resolve this checkout during tests.
	if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source}); err != nil {
		t.Fatal(err)
	}
	preview := newCommandContext("", map[string]bool{"dry-run": true, "json": true}, nil)
	if err := command.Handle(preview); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Applied bool `json:"applied"`
		Plan    struct {
			Target string   `json:"target"`
			Files  []string `json:"files"`
		} `json:"plan"`
	}
	if err := json.Unmarshal([]byte(preview.output.String()), &result); err != nil || result.Applied || result.Plan.Target != "modules/"+metadata.Name || len(result.Plan.Files) == 0 {
		t.Fatalf("preview %q: %v", preview.output.String(), err)
	}
	if exists(filepath.Join(root, "modules", metadata.Name)) {
		t.Fatal("preview wrote source")
	}
	human := newCommandContext("", map[string]bool{"dry-run": true}, map[string]string{"path": "modules/custom"})
	if err := command.Handle(human); err != nil || !human.said("modules/custom") || !human.said("No files changed") {
		t.Fatalf("human preview: %v %v", err, human.messages)
	}
	for _, flags := range []map[string]bool{nil, {"json": true}} {
		if err := command.Handle(newCommandContext("y\n", flags, nil)); err == nil || !strings.Contains(err.Error(), "--yes") {
			t.Fatalf("non-interactive adoption without --yes: %v", err)
		}
	}
	applied := newCommandContext("", map[string]bool{"yes": true}, map[string]string{"path": "modules/custom"})
	if err := command.Handle(applied); err != nil || !applied.said("Source adopted") {
		t.Fatalf("apply: %v %v", err, applied.messages)
	}
	if !exists(filepath.Join(root, "modules", "custom", "go.mod")) {
		t.Fatal("source not adopted")
	}
	again := newCommandContext("", nil, map[string]string{"path": "modules/custom"})
	if err := command.Handle(again); err != nil || !again.said("already application-owned") {
		t.Fatalf("repeat: %v %v", err, again.messages)
	}
}

func TestPublishMetadataAndAllTag(t *testing.T) {
	publish := NewPublish("demo:publish", installation.Host{}, nil, true)
	if publish.Signature() != "demo:publish" || publish.Description() == "" {
		t.Fatal("command metadata missing")
	}
	names := []string{}
	for _, flag := range publish.Extend().Flags {
		switch flag := flag.(type) {
		case *command.BoolFlag:
			names = append(names, flag.Name)
		case *command.StringFlag:
			names = append(names, flag.Name)
		}
	}
	if strings.Join(names, ",") != "tag,force,update,dry-run,interactive,yes,json,ui,accessible,no-color,recover" {
		t.Fatalf("flags: %v", names)
	}
	tags, err := publicationTags("all", true)
	if metadata.PublishMigrations && err == nil {
		found := false
		for _, tag := range tags {
			found = found || tag == "migrations"
		}
		if !found {
			t.Fatalf("all with migrations enabled omitted migrations: %v", tags)
		}
	}
	if tags, err := publicationTags("", false); err != nil || len(tags) != 1 || tags[0] != "config" {
		t.Fatalf("empty tag defaults to config: %v %v", tags, err)
	}
}
