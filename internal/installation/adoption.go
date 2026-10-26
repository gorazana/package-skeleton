package installation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/build"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/gorazana/package-skeleton/internal/ownership"
)

// AdoptionOptions transfers a complete, explicit runtime source tree into a
// host-owned local Go module. Imports retain their canonical identity; a native
// go.mod replacement points them at the copy. No downloaded module cache or
// existing application-owned tree is edited or deleted.
type AdoptionOptions struct {
	// Source defaults to the module directory resolved by Go, as Goravel's native
	// package asset reader does. Overriding it is useful for source workbenches.
	Source string
	Target string
	// Roots may extend the conventional runtime selection; paths must remain
	// inside the module. Secrets, VCS state and nested development modules are
	// always excluded. Nil selects the conventional package roots below.
	Roots []string
}
type AdoptionPlan struct {
	Module       string   `json:"module"`
	Target       string   `json:"target"`
	Files        []string `json:"files"`
	AlreadyOwned bool     `json:"already_owned"`
	root         string
	changes      []ownership.Change
}
type sourceRecord struct {
	Schema  int                  `json:"schema"`
	Module  string               `json:"module"`
	Target  string               `json:"target"`
	Version string               `json:"source_version"`
	Files   []ownership.Resource `json:"files"`
}

func (p AdoptionPlan) Apply(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.AlreadyOwned {
		return nil
	}
	return ownership.ApplyWithDirectories(ctx, p.root, p.changes, []string{p.Target})
}

func (h Host) PrepareAdoption(options AdoptionOptions) (AdoptionPlan, error) {
	result := AdoptionPlan{Module: metadata.Module, root: h.root, Target: options.Target, Files: []string{}}
	if result.Target == "" {
		result.Target = "modules/" + metadata.Name
	}
	// Reuse the ownership validator, including portable/VCS/reserved-name rules.
	probe := ownership.Ledger{Schema: 1, Module: metadata.Module, Resources: []ownership.Resource{{Group: "source", Source: "go.mod", Target: result.Target + "/go.mod", Mode: ownership.ApplicationOwned, Hash: ownership.Digest(nil)}}}
	if err := probe.Validate(); err != nil {
		return result, err
	}
	if result.Target == ".gorazana" || strings.HasPrefix(result.Target, ".gorazana/") {
		return result, errors.New("source ownership cannot target installation state")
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
	moduleImage, err := observe("go.mod")
	if err != nil {
		return result, err
	}
	if !moduleImage.Exists {
		return result, errors.New("source ownership requires a consuming application go.mod")
	}
	hostModule, err := modfile.Parse("go.mod", moduleImage.Data, nil)
	if err != nil {
		return result, err
	}
	if hostModule.Module == nil || hostModule.Module.Mod.Path != h.Module {
		return result, errors.New("host go.mod does not match the native Goravel application")
	}
	recordPath := ".gorazana/packages/" + metadata.Name + ".source.json"
	recordImage, err := observe(recordPath)
	if err != nil {
		return result, err
	}
	if recordImage.Exists {
		var record sourceRecord
		decoder := json.NewDecoder(bytes.NewReader(recordImage.Data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&record); err != nil {
			return result, fmt.Errorf("read source ownership record: %w", err)
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			return result, errors.New("source ownership record contains trailing data")
		}
		if record.Schema != 1 || record.Module != metadata.Module || record.Target != result.Target {
			return result, errors.New("existing source ownership has a different module or target; automatic relocation is refused")
		}
		ownedModule, err := ownership.Snapshot(h.root, result.Target+"/go.mod")
		if err != nil {
			return result, err
		}
		parsed, err := modfile.Parse("owned/go.mod", ownedModule.Data, nil)
		if err != nil || parsed.Module == nil || parsed.Module.Mod.Path != metadata.Module {
			return result, errors.New("owned source module identity changed; reconcile it manually")
		}
		for _, replace := range hostModule.Replace {
			if replace.Old.Path == metadata.Module && replace.New.Version == "" && filepath.Clean(replace.New.Path) == filepath.FromSlash(result.Target) {
				result.AlreadyOwned = true
				return result, nil
			}
		}
		return result, errors.New("owned source exists but the host no longer selects it; no source was overwritten")
	}
	absoluteTarget := filepath.Join(h.root, filepath.FromSlash(result.Target))
	if _, err := os.Lstat(absoluteTarget); !errors.Is(err, fs.ErrNotExist) {
		return result, fmt.Errorf("source target must be a new directory: %s", result.Target)
	}
	source := options.Source
	if source == "" {
		pkg, err := build.Import(metadata.Module, "", build.FindOnly)
		if err != nil {
			return result, fmt.Errorf("locate package source with the Go toolchain: %w", err)
		}
		source = pkg.Dir
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return result, err
	}
	rootInfo, err := os.Lstat(source)
	if err != nil {
		return result, err
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return result, errors.New("source module must be a real directory")
	}
	sourceRoot, err := os.OpenRoot(source)
	if err != nil {
		return result, err
	}
	defer sourceRoot.Close()
	moduleData, err := sourceRoot.ReadFile("go.mod")
	if err != nil {
		return result, err
	}
	packageModule, err := modfile.Parse("source/go.mod", moduleData, nil)
	if err != nil {
		return result, err
	}
	if packageModule.Module == nil || packageModule.Module.Mod.Path != metadata.Module {
		return result, errors.New("source module identity does not match this package")
	}
	for _, replace := range packageModule.Replace {
		if replace.New.Version == "" {
			return result, fmt.Errorf("source module contains local replacement %s; publish a self-contained package before transferring ownership", replace.Old.Path)
		}
	}
	required := false
	for _, require := range hostModule.Require {
		if require.Mod.Path == metadata.Module {
			required = true
		}
	}
	if !required {
		return result, fmt.Errorf("install %s with native package:install before adopting its source", metadata.Module)
	}
	roots := options.Roots
	if roots == nil {
		roots = []string{"go.mod", "go.sum", "package.go", "skeleton_service_provider.go", "LICENSE", "README.md", "package.gorazana.json", "app", "http", "contracts", "config", "core", "database", "facades", "routes", "resources", "internal", "setup", "cmd", "tests", "docs"}
	}
	sources := map[string][]byte{}
	size := int64(0)
	for _, entry := range roots {
		check := ownership.Ledger{Schema: 1, Module: metadata.Module, Resources: []ownership.Resource{{Group: "source", Source: entry, Target: "modules/probe", Mode: ownership.Embedded}}}
		if err := check.Validate(); err != nil {
			return result, err
		}
		// A custom root can begin below a link, so inspecting only WalkDir's
		// final entry is insufficient. Reject every existing source ancestor.
		for index := range strings.Split(entry, "/") {
			prefix := strings.Join(strings.Split(entry, "/")[:index+1], "/")
			info, err := sourceRoot.Lstat(prefix)
			if errors.Is(err, fs.ErrNotExist) {
				break
			}
			if err != nil {
				return result, err
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return result, fmt.Errorf("source export refuses symbolic link %s", prefix)
			}
		}
		err := fs.WalkDir(sourceRoot.FS(), entry, func(name string, item fs.DirEntry, walkErr error) error {
			if errors.Is(walkErr, fs.ErrNotExist) && name == entry {
				return nil
			}
			if walkErr != nil {
				return walkErr
			}
			if excludedOwnedSource(name) {
				if item.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if item.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("source export refuses symbolic link %s", name)
			}
			if item.IsDir() {
				if name != "." {
					if _, err := sourceRoot.Lstat(path.Join(name, "go.mod")); err == nil {
						return fs.SkipDir
					} else if !errors.Is(err, fs.ErrNotExist) {
						return err
					}
				}
				return nil
			}
			info, err := item.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("source export requires regular files: %s", name)
			}
			if _, exists := sources[name]; exists {
				return nil
			}
			if info.Size() > 16<<20 {
				return fmt.Errorf("source file exceeds 16 MiB safety limit: %s", name)
			}
			data, err := sourceRoot.ReadFile(name)
			if err != nil {
				return err
			}
			size += int64(len(data))
			if size > 64<<20 {
				return errors.New("source export exceeds 64 MiB; keep large runtime data outside the package")
			}
			sources[name] = data
			return nil
		})
		if err != nil {
			return result, err
		}
	}
	if _, ok := sources["go.mod"]; !ok {
		return result, errors.New("source ownership roots must include go.mod")
	}
	writes := map[string][]byte{}
	record := sourceRecord{Schema: 1, Module: metadata.Module, Target: result.Target, Version: packageVersion(), Files: []ownership.Resource{}}
	for name, data := range sources {
		target := path.Join(result.Target, name)
		writes[target] = data
		result.Files = append(result.Files, target)
		record.Files = append(record.Files, ownership.Resource{Group: "source", Source: name, Target: target, Mode: ownership.ApplicationOwned, Hash: ownership.Digest(data)})
	}
	sort.Strings(result.Files)
	sort.Slice(record.Files, func(i, j int) bool { return record.Files[i].Target < record.Files[j].Target })
	// An existing development replacement may point at the source checkout. The
	// explicit adoption plan changes it to the new local copy, preserving imports.
	replacements := append([]*modfile.Replace(nil), hostModule.Replace...)
	for _, replace := range replacements {
		if replace.Old.Path == metadata.Module {
			if err := hostModule.DropReplace(replace.Old.Path, replace.Old.Version); err != nil {
				return result, err
			}
		}
	}
	if err := hostModule.AddReplace(metadata.Module, "", "./"+result.Target, ""); err != nil {
		return result, err
	}
	hostModule.Cleanup()
	formatted, err := hostModule.Format()
	if err != nil {
		return result, err
	}
	writes["go.mod"] = formatted
	if err := h.stageWiring(writes, observe, metadata.WithMigrations); err != nil {
		return result, err
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return result, err
	}
	writes[recordPath] = append(data, '\n')
	changes, err := ownership.Changes(h.root, writes)
	if err != nil {
		return result, err
	}
	changed := map[string]bool{}
	for _, change := range changes {
		if initial, ok := observed[change.Path]; ok && !sameImage(initial, change.Before) {
			return result, fmt.Errorf("host changed during source preview: %s", change.Path)
		}
		changed[change.Path] = true
	}
	for name, image := range observed {
		if !changed[name] {
			changes = append(changes, ownership.Change{Path: name, Before: image, After: image})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	result.changes = changes
	return result, nil
}
func excludedOwnedSource(name string) bool {
	lower := strings.ToLower(name)
	for _, prefix := range []string{"internal/scaffold", "cmd/configure", "tests/generation", "workbench", "docs/superpowers", "docs/research"} {
		if lower == prefix || strings.HasPrefix(lower, prefix+"/") {
			return true
		}
	}
	for _, part := range strings.Split(lower, "/") {
		if strings.HasPrefix(part, ".") || part == "node_modules" || part == "vendor" || part == "coverage" || part == "tmp" {
			return true
		}
	}
	base := path.Base(lower)
	for _, suffix := range []string{".env", ".key", ".pem", ".p12", ".pfx", ".sqlite", ".sqlite3", ".db", ".log", ".zip", ".tar", ".tar.gz", ".exe", ".test"} {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	return strings.HasSuffix(base, "~") || strings.HasSuffix(base, ".bak")
}
