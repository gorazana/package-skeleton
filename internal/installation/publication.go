package installation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"

	nativefile "github.com/goravel/framework/support/file"

	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/gorazana/package-skeleton/internal/ownership"
)

// PublicationOptions adds ownership-aware application to native Goravel
// publication groups. Native vendor:publish remains available; this command adds
// preview, provenance, guarded updates and rollback, which vendor:publish does
// not provide. Source lookup and provider/migration wiring remain Goravel-native.
type PublicationOptions struct {
	Tags           []string
	Force          bool
	Update         bool
	WithMigrations bool
	// ReadResource is an optional package-author override, also used by tests.
	// Names are validated against the package's native publication groups.
	ReadResource func(string) ([]byte, error)
}
type PublicationPlan struct {
	Decisions []ownership.Decision `json:"resources"`
	Files     []string             `json:"files"`
	root      string
	ledger    string
	changes   []ownership.Change
}

func (p PublicationPlan) LedgerPath() string {
	return filepath.Join(p.root, filepath.FromSlash(p.ledger))
}
func (p PublicationPlan) Apply(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return ownership.ApplyContext(ctx, p.root, p.changes)
}
func (h Host) Recover() error { return ownership.Recover(h.root) }
func (h Host) Root() string   { return h.root }

func (h Host) PreparePublication(options PublicationOptions) (PublicationPlan, error) {
	result := PublicationPlan{root: h.root, ledger: ".gorazana/packages/" + metadata.Name + ".json"}
	if h.root == "" || h.Module == "" {
		return result, errors.New("run publishing from the consuming application's source root")
	}
	if len(options.Tags) == 0 {
		return result, errors.New("select at least one publication group")
	}
	if options.ReadResource == nil {
		options.ReadResource = func(name string) ([]byte, error) {
			text, err := nativefile.GetPackageContent(metadata.Module, name)
			return []byte(text), err
		}
	}
	groups := h.Groups()
	selected := map[string]bool{}
	desired := ownership.Ledger{Schema: 1, Module: metadata.Module, Version: packageVersion(), Resources: []ownership.Resource{}}
	contents := map[string][]byte{}
	for _, group := range options.Tags {
		if selected[group] {
			continue
		}
		selected[group] = true
		if !metadata.CanPublish(group) || len(groups[group]) == 0 {
			return result, fmt.Errorf("publication group %q is not enabled by this package", group)
		}
		for source, target := range groups[group] {
			relative, err := relativeHostPath(h.root, target)
			if err != nil {
				return result, err
			}
			data, err := options.ReadResource(source)
			if err != nil {
				return result, fmt.Errorf("read %s: %w", source, err)
			}
			contents[source] = data
			desired.Resources = append(desired.Resources, ownership.Resource{Group: group, Source: source, Target: relative, Mode: ownership.Publishable, Hash: ownership.Digest(data)})
		}
	}
	sort.Slice(desired.Resources, func(i, j int) bool { return desired.Resources[i].Target < desired.Resources[j].Target })
	if err := desired.Validate(); err != nil {
		return result, err
	}
	observed := map[string]ownership.Image{}
	observe := func(name string) (ownership.Image, error) {
		if image, ok := observed[name]; ok {
			return image, nil
		}
		image, err := ownership.Snapshot(h.root, name)
		if err == nil {
			observed[name] = image
		}
		return image, err
	}
	ledgerImage, err := observe(result.ledger)
	if err != nil {
		return result, err
	}
	previous := ownership.Ledger{Schema: 1, Module: metadata.Module, Version: desired.Version, Resources: []ownership.Resource{}}
	if ledgerImage.Exists {
		decoder := json.NewDecoder(bytes.NewReader(ledgerImage.Data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&previous); err != nil {
			return result, fmt.Errorf("read publication ledger: %w", err)
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			return result, errors.New("publication ledger contains trailing data")
		}
		if err := previous.Validate(); err != nil {
			return result, err
		}
		if previous.Module != metadata.Module {
			return result, errors.New("publication ledger belongs to another module")
		}
	}
	decisions, err := ownership.Plan(h.root, desired, &previous, contents)
	if err != nil {
		return result, err
	}
	records := map[string]ownership.Resource{}
	for _, resource := range previous.Resources {
		records[resource.Target] = resource
	}
	writes := map[string][]byte{}
	for _, decision := range decisions {
		resource := decision.Resource
		image, err := observe(resource.Target)
		if err != nil {
			return result, err
		}
		if old, ok := records[resource.Target]; ok && old.Mode == ownership.ApplicationOwned {
			return result, fmt.Errorf("%s is application-owned and cannot be reclaimed by publishing", resource.Target)
		}
		switch decision.Action {
		case ownership.Conflict:
			if options.Force {
				decision.Action = ownership.Update
				decision.Reason = "explicit force overwrites this file"
			} else if options.Update {
				return result, fmt.Errorf("update conflict at %s: %s; reconcile the application edit before updating", resource.Target, decision.Reason)
			} else {
				decision.Action = ownership.Preserve
				decision.Reason = "existing application file retained"
			}
		case ownership.Update:
			if !options.Update && !options.Force {
				decision.Action = ownership.Preserve
				decision.Reason = "use --update to update an unmodified tracked resource"
			}
		}
		if decision.Action == ownership.Create || decision.Action == ownership.Update {
			writes[resource.Target] = contents[resource.Source]
			records[resource.Target] = resource
		} else if decision.Action == ownership.Preserve {
			// Do not acquire ownership of pre-existing identical application files.
			if old, tracked := records[resource.Target]; tracked && image.Hash == resource.Hash && old.Mode == ownership.Publishable {
				records[resource.Target] = resource
			}
		}
		result.Decisions = append(result.Decisions, decision)
	}
	if err := h.stageWiring(writes, observe, options.WithMigrations); err != nil {
		return result, err
	}
	updated := ownership.Ledger{Schema: 1, Module: metadata.Module, Version: desired.Version, Resources: []ownership.Resource{}}
	for _, resource := range records {
		updated.Resources = append(updated.Resources, resource)
	}
	sort.Slice(updated.Resources, func(i, j int) bool { return updated.Resources[i].Target < updated.Resources[j].Target })
	data, err := json.MarshalIndent(updated, "", "  ")
	if err != nil {
		return result, err
	}
	writes[result.ledger] = append(data, '\n')
	changes, err := ownership.Changes(h.root, writes)
	if err != nil {
		return result, err
	}
	changed := map[string]bool{}
	for _, change := range changes {
		if initial, ok := observed[change.Path]; ok && !sameImage(initial, change.Before) {
			return result, fmt.Errorf("host changed during publication preview: %s", change.Path)
		}
		changed[change.Path] = true
		result.Files = append(result.Files, change.Path)
	}
	// Include read guards for bootstrap inputs and preserved user resources.
	// Apply validates them under the same lock without rewriting them.
	for name, image := range observed {
		if !changed[name] {
			changes = append(changes, ownership.Change{Path: name, Before: image, After: image})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	result.changes = changes
	return result, nil
}
func relativeHostPath(root, name string) (string, error) {
	relative, err := filepath.Rel(root, name)
	if err != nil || relative == "." || relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path must remain inside application: %s", name)
	}
	return filepath.ToSlash(relative), nil
}
func writeStage(root, name string, data []byte, mode fs.FileMode) error {
	file := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		return err
	}
	return os.WriteFile(file, data, mode)
}
func sameImage(a, b ownership.Image) bool {
	return a.Exists == b.Exists && (!a.Exists || (a.Hash == b.Hash && a.Mode == b.Mode))
}
func packageVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Path == metadata.Module && info.Main.Version != "" {
			return info.Main.Version
		}
		for _, module := range info.Deps {
			if module.Path == metadata.Module {
				return module.Version
			}
		}
	}
	return "development"
}

// stageWiring uses Goravel's source modifiers on a disposable host copy. It
// updates the candidate map only; the real host remains unchanged until Apply.
func (h Host) stageWiring(writes map[string][]byte, observe func(string) (ownership.Image, error), withMigrations bool) error {
	stage, err := os.MkdirTemp("", "gorazana-publication-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	staged := h
	relocate := func(name string) (string, error) {
		relative, err := relativeHostPath(h.root, name)
		if err != nil {
			return "", err
		}
		return filepath.Join(stage, filepath.FromSlash(relative)), nil
	}
	for _, pair := range []struct {
		original    string
		destination *string
	}{{h.ConfigFile, &staged.ConfigFile}, {h.ProviderFile, &staged.ProviderFile}, {h.StubDirectory, &staged.StubDirectory}, {h.bootstrap, &staged.bootstrap}, {h.legacy, &staged.legacy}} {
		name, err := relocate(pair.original)
		if err != nil {
			return err
		}
		*pair.destination = name
	}
	staged.Migrations = append([]MigrationTarget(nil), h.Migrations...)
	for i, migration := range h.Migrations {
		name, err := relocate(migration.File)
		if err != nil {
			return err
		}
		staged.Migrations[i].File = name
	}
	if len(staged.Migrations) > 0 {
		staged.MigrationFile = staged.Migrations[0].File
	} else {
		staged.MigrationFile = ""
	}
	staged.root = stage
	nativePaths := []string{filepath.Join(h.root, "go.mod"), h.ConfigFile, h.ProviderFile, h.legacy, filepath.Join(h.bootstrap, "app.go"), filepath.Join(h.bootstrap, "providers.go"), filepath.Join(h.bootstrap, "migrations.go")}
	for _, migration := range h.Migrations {
		nativePaths = append(nativePaths, migration.File)
	}
	for _, absolute := range nativePaths {
		relative, err := relativeHostPath(h.root, absolute)
		if err != nil {
			return err
		}
		image, err := observe(relative)
		if err != nil {
			return err
		}
		if image.Exists {
			if err := writeStage(stage, relative, image.Data, fs.FileMode(image.Mode)); err != nil {
				return err
			}
		}
	}
	for name, data := range writes {
		if err := writeStage(stage, name, data, 0644); err != nil {
			return err
		}
	}
	if err := staged.Sync(withMigrations); err != nil {
		return fmt.Errorf("native registration preflight: %w", err)
	}
	for _, absolute := range []string{h.legacy, filepath.Join(h.bootstrap, "app.go"), filepath.Join(h.bootstrap, "providers.go"), filepath.Join(h.bootstrap, "migrations.go")} {
		relative, err := relativeHostPath(h.root, absolute)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(stage, filepath.FromSlash(relative)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		writes[relative] = data
	}
	return nil
}
