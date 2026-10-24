package scaffold

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
)

// These cases protect the boundary between the package the manifest owns and
// unrelated files in a developer's checkout. Removing a directory wholesale or
// treating every existing destination as replaceable must fail these checks.
func TestInPlaceRewritesTheCheckoutAndRemovesTemplateArtifacts(t *testing.T) {
	source := inPlaceFixture(t)
	before, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Generate(source, inPlaceOptions(t))
	if err != nil {
		t.Fatalf("configure the current checkout: %v", err)
	}
	if !result.InPlace || result.Output != source {
		t.Fatalf("output = %q; want original checkout %q", result.Output, source)
	}
	after, err := os.Stat(source)
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("source directory was replaced: %v", err)
	}
	for name, want := range map[string]string{
		"go.mod":                        "module example.com/acme/parcel/v2",
		"parcel.go":                     "type ParcelServiceProvider struct{}",
		"README.md":                     "# parcel",
		"internal/metadata/metadata.go": "WithMigrations = true",
		"database/migrations/create_parcel_records.go": "CreateParcelRecords",
		"workbench/go.mod": "example.com/acme/parcel/v2 v2.0.0",
	} {
		if got := read(t, filepath.Join(source, filepath.FromSlash(name))); !strings.Contains(got, want) {
			t.Errorf("%s: missing %q in %s", name, want, got)
		}
	}
	for _, name := range []string{"skeleton.go", "database/migrations/create_skeleton_records.go", "cmd/configure", "internal/scaffold", "tests/generation", "docs/research", "docs/superpowers", "docs/RESEARCH.md", "docs/IMPLEMENTATION_STATUS.md", "docs/VERIFICATION.md", "README.package.md", "template.json"} {
		if _, err := os.Lstat(filepath.Join(source, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("template path remains: %s (%v)", name, err)
		}
	}
	if len(result.Removed) == 0 {
		t.Fatal("result must describe removed template paths")
	}
	for _, name := range result.Removed {
		if _, err := os.Lstat(filepath.Join(source, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("reported removed path still exists: %s (%v)", name, err)
		}
	}
	for name, want := range inPlacePreservedFiles {
		if got := read(t, filepath.Join(source, filepath.FromSlash(name))); got != want {
			t.Errorf("unrelated file changed: %s: %q", name, got)
		}
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".goravel-configure-") {
			t.Errorf("transaction directory remains: %s", e.Name())
		}
	}
}

func TestInPlaceDryRunDoesNotWrite(t *testing.T) {
	source := inPlaceFixture(t)
	before := snapshotTree(t, source)
	options := inPlaceOptions(t)
	options.DryRun = true
	result, err := Generate(source, options)
	if err != nil {
		t.Fatal(err)
	}
	if !result.InPlace || !result.DryRun || len(result.Files) == 0 || len(result.Removed) == 0 || result.Output != source {
		t.Fatalf("invalid dry-run report: %+v", result)
	}
	if after := snapshotTree(t, source); !reflect.DeepEqual(before, after) {
		t.Fatal("dry run changed the checkout")
	}
}

func TestInPlaceAndNewDirectoryProduceTheSamePackage(t *testing.T) {
	source := inPlaceFixture(t)
	options := inPlaceOptions(t)
	options.InPlace = false
	options.Output = filepath.Join(tempDir(t), "package")
	copied, err := Generate(source, options)
	if err != nil {
		t.Fatal(err)
	}
	configured, err := Generate(source, inPlaceOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	if copied.InPlace || !configured.InPlace || !reflect.DeepEqual(copied.Files, configured.Files) {
		t.Fatalf("generation modes disagree: copy=%+v, in-place=%+v", copied, configured)
	}
	for _, name := range copied.Files {
		copyPath := filepath.Join(copied.Output, filepath.FromSlash(name))
		inPlacePath := filepath.Join(configured.Output, filepath.FromSlash(name))
		if read(t, copyPath) != read(t, inPlacePath) {
			t.Errorf("different generated content: %s", name)
		}
		copyInfo, copyErr := os.Stat(copyPath)
		inPlaceInfo, inPlaceErr := os.Stat(inPlacePath)
		if copyErr != nil || inPlaceErr != nil || copyInfo.Mode() != inPlaceInfo.Mode() {
			t.Errorf("different generated permissions: %s (%v, %v)", name, copyErr, inPlaceErr)
		}
	}
}

func TestInPlaceRefusesConflictsBeforeWriting(t *testing.T) {
	for _, kind := range []string{"output option", "invalid metadata", "renamed file", "case-only collision", "destination directory", "destination parent", "unowned README", "invalid Go"} {
		t.Run(kind, func(t *testing.T) {
			source := inPlaceFixture(t)
			options := inPlaceOptions(t)
			switch kind {
			case "output option":
				options.Output = filepath.Join(tempDir(t), "unexpected")
			case "invalid metadata":
				options.Module = "https://example.com/package"
			case "renamed file":
				write(t, filepath.Join(source, "parcel.go"), "my existing file")
			case "case-only collision":
				write(t, filepath.Join(source, "Parcel.go"), "my existing file")
			case "destination directory":
				if err := os.Mkdir(filepath.Join(source, "parcel.go"), 0755); err != nil {
					t.Fatal(err)
				}
			case "destination parent":
				editInPlaceManifest(t, source, func(config map[string]any) {
					config["entries"] = append(config["entries"].([]any), map[string]any{"source": "extra.txt", "target": "new/nested.txt"})
				})
				write(t, filepath.Join(source, "extra.txt"), "template extra")
				write(t, filepath.Join(source, "new"), "my existing file")
			case "unowned README":
				editInPlaceManifest(t, source, func(config map[string]any) {
					config["cleanup"] = config["cleanup"].([]any)[1:]
				})
			case "invalid Go":
				write(t, filepath.Join(source, "skeleton.go"), "package skeleton\nfunc broken(\n")
			}
			before := snapshotTree(t, source)
			if _, err := Generate(source, options); err == nil {
				t.Fatal("accepted unsafe in-place configuration")
			}
			if !reflect.DeepEqual(before, snapshotTree(t, source)) {
				t.Fatal("preflight error changed the checkout")
			}
			if options.Output != "" {
				if _, err := os.Lstat(options.Output); !os.IsNotExist(err) {
					t.Errorf("conflicting output option created a directory: %v", err)
				}
			}
		})
	}
}

func TestInPlaceValidatesCleanupScopeBeforeWriting(t *testing.T) {
	for _, name := range []string{"../escape", "/absolute", ".", ".git", ".git/config", "docs/.git/config", "workbench", "workbench/.env", "workbench/database/local.sqlite", "resources"} {
		t.Run(name, func(t *testing.T) {
			source := inPlaceFixture(t)
			editInPlaceManifest(t, source, func(config map[string]any) {
				config["cleanup"] = append(config["cleanup"].([]any), name)
			})
			before := snapshotTree(t, source)
			_, err := Generate(source, inPlaceOptions(t))
			if err == nil || !strings.Contains(err.Error(), "cleanup") {
				t.Fatalf("wanted invalid cleanup error for %q, got %v", name, err)
			}
			if !reflect.DeepEqual(before, snapshotTree(t, source)) {
				t.Fatal("invalid cleanup modified the checkout")
			}
		})
	}
}

func TestInPlaceNeverFollowsAffectedSymlinks(t *testing.T) {
	for _, kind := range []string{"cleanup root", "cleanup child", "cleanup ancestor", "destination", "destination ancestor"} {
		t.Run(kind, func(t *testing.T) {
			source := inPlaceFixture(t)
			external := tempDir(t)
			write(t, filepath.Join(external, "keep.txt"), "keep external content")
			switch kind {
			case "cleanup root":
				if err := os.RemoveAll(filepath.Join(source, "cmd/configure")); err != nil {
					t.Fatal(err)
				}
				symlink(t, external, filepath.Join(source, "cmd/configure"))
			case "cleanup child":
				symlink(t, external, filepath.Join(source, "cmd/configure/linked"))
			case "cleanup ancestor":
				if err := os.RemoveAll(filepath.Join(source, "docs")); err != nil {
					t.Fatal(err)
				}
				symlink(t, external, filepath.Join(source, "docs"))
			case "destination":
				symlink(t, filepath.Join(external, "keep.txt"), filepath.Join(source, "parcel.go"))
			case "destination ancestor":
				editInPlaceManifest(t, source, func(config map[string]any) {
					config["entries"] = append(config["entries"].([]any), map[string]any{"source": "extra.txt", "target": "new/nested.txt"})
				})
				write(t, filepath.Join(source, "extra.txt"), "template extra")
				symlink(t, external, filepath.Join(source, "new"))
			}
			before := snapshotTree(t, source)
			externalBefore := snapshotTree(t, external)
			_, err := Generate(source, inPlaceOptions(t))
			if err == nil || !strings.Contains(err.Error(), "symlink") {
				t.Fatalf("wanted symlink error, got %v", err)
			}
			if !reflect.DeepEqual(before, snapshotTree(t, source)) || !reflect.DeepEqual(externalBefore, snapshotTree(t, external)) {
				t.Fatal("symlink preflight modified source or external files")
			}
		})
	}
}

func TestInPlaceLeavesUnselectedAndRuntimeSymlinksUntouched(t *testing.T) {
	source := inPlaceFixture(t)
	external := filepath.Join(tempDir(t), "env")
	write(t, external, "SKELETON_SECRET=keep\n")
	if err := os.Remove(filepath.Join(source, "workbench/.env")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"personal-link", "workbench/.env"} {
		symlink(t, external, filepath.Join(source, filepath.FromSlash(name)))
	}
	if _, err := Generate(source, inPlaceOptions(t)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"personal-link", "workbench/.env"} {
		target, err := os.Readlink(filepath.Join(source, filepath.FromSlash(name)))
		if err != nil || target != external {
			t.Errorf("preserved symlink changed: %s (%s, %v)", name, target, err)
		}
	}
	if read(t, external) != "SKELETON_SECRET=keep\n" {
		t.Fatal("followed and transformed an unrelated symlink")
	}
}

func TestInPlaceRollsBackAfterInstallationHasStarted(t *testing.T) {
	source := inPlaceFixture(t)
	before := snapshotTree(t, source)
	root, err := os.OpenRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	config, err := readManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	files, err := collect(root, config, Result{Module: "example.com/acme/parcel/v2", Package: "parcel", Provider: "ParcelServiceProvider", WithMigrations: true})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planInPlace(root, config, files)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := stageInPlace(root, plan, files)
	if err != nil {
		t.Fatal(err)
	}
	// A missing second staged file forces a real filesystem error after the
	// originals are backed up and the first transformed file is installed.
	missing := filepath.Join(tx.directory, "stage", filepath.FromSlash(files[1].name))
	if err := root.Remove(missing); err != nil {
		t.Fatal(err)
	}
	err = tx.commit()
	if err == nil || !strings.Contains(err.Error(), "original files restored") {
		t.Fatalf("wanted a restored transaction failure, got %v", err)
	}
	if len(tx.installed) == 0 || len(tx.backedUp) != len(plan.originals) {
		t.Fatal("the test did not reach a partial installation")
	}
	if !reflect.DeepEqual(before, snapshotTree(t, source)) {
		t.Fatal("rollback did not restore original paths, bytes, and permissions")
	}
}

func TestInPlaceRejectsASourceChangedAfterCollection(t *testing.T) {
	source := inPlaceFixture(t)
	root, err := os.OpenRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	config, err := readManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	files, err := collect(root, config, Result{Module: "example.com/acme/parcel", Package: "parcel", Provider: "ParcelServiceProvider"})
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(source, "skeleton.go")
	write(t, name, read(t, name)+"\n// A local edit made after collection.\n")
	before := snapshotTree(t, source)
	_, err = planInPlace(root, config, files)
	if err == nil || !strings.Contains(err.Error(), "source changed") {
		t.Fatalf("wanted stale source error, got %v", err)
	}
	if !reflect.DeepEqual(before, snapshotTree(t, source)) {
		t.Fatal("stale source validation changed files")
	}
}

func editInPlaceManifest(t *testing.T, source string, edit func(map[string]any)) {
	t.Helper()
	var config map[string]any
	if err := json.Unmarshal([]byte(read(t, filepath.Join(source, "template.json"))), &config); err != nil {
		t.Fatal(err)
	}
	edit(config)
	b, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(source, "template.json"), string(b))
}

var inPlacePreservedFiles = map[string]string{
	".git/config":                         "[remote \"origin\"]\nurl = example.com/existing.git\n",
	".git/HEAD":                           "ref: refs/heads/my-package\n",
	".git/index":                          "existing staged state",
	"notes/personal.txt":                  "keep my notes",
	"cmd/other/custom.txt":                "keep this command",
	"workbench/.env":                      "LOCAL_SECRET=keep\n",
	"workbench/.env.local":                "LOCAL_SECRET=also-keep\n",
	"workbench/database/local.sqlite":     "keep database bytes",
	"workbench/database/local.sqlite-wal": "keep database sidecar bytes",
	"workbench/storage/logs/app.log":      "keep local logs",
	"resources/build/cache":               "keep build cache",
	"resources/.git/config":               "keep nested git metadata",
}

func inPlaceFixture(t *testing.T) string {
	t.Helper()
	source := fixture(t)
	var config map[string]any
	if err := json.Unmarshal([]byte(read(t, filepath.Join(source, "template.json"))), &config); err != nil {
		t.Fatal(err)
	}
	config["cleanup"] = []string{"README.md", "README.package.md", "template.json", "cmd/configure", "internal/scaffold", "tests/generation", "docs/research", "docs/superpowers", "docs/RESEARCH.md", "docs/IMPLEMENTATION_STATUS.md", "docs/VERIFICATION.md"}
	b, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(source, "template.json"), string(b))
	for name, data := range map[string]string{
		"README.md":                     "The template README",
		"internal/scaffold/scaffold.go": "template authoring utility",
		"docs/research/notes.md":        "template research",
		"docs/RESEARCH.md":              "template research",
		"docs/IMPLEMENTATION_STATUS.md": "template implementation status",
		"docs/VERIFICATION.md":          "template verification",
	} {
		write(t, filepath.Join(source, filepath.FromSlash(name)), data)
	}
	for name, data := range inPlacePreservedFiles {
		write(t, filepath.Join(source, filepath.FromSlash(name)), data)
	}
	return source
}

func inPlaceOptions(t *testing.T) Options {
	t.Helper()
	return Options{Module: "example.com/acme/parcel/v2", Package: "parcel", Description: "A parcel package.", Author: "Acme", WithMigrations: true, InPlace: true}
}

type treeEntry struct {
	mode fs.FileMode
	data string
}

func snapshotTree(t *testing.T, root string) map[string]treeEntry {
	t.Helper()
	entries := map[string]treeEntry{}
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		var data string
		if entry.Type()&os.ModeSymlink != 0 {
			data, err = os.Readlink(name)
		} else if !entry.IsDir() {
			var b []byte
			b, err = os.ReadFile(name)
			data = string(b)
		}
		if err != nil {
			return err
		}
		entries[filepath.ToSlash(rel)] = treeEntry{mode: info.Mode(), data: data}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestInPlaceCleanupNeverDeletesNestedRepositoriesOrSpecialFiles(t *testing.T) {
	for _, kind := range []string{"nested git", "named pipe"} {
		t.Run(kind, func(t *testing.T) {
			source := inPlaceFixture(t)
			switch kind {
			case "nested git":
				// A clone dropped inside a template-only directory keeps its history.
				write(t, filepath.Join(source, "docs", "research", "notes", ".git", "HEAD"), "ref: refs/heads/main\n")
			case "named pipe":
				if err := syscall.Mkfifo(filepath.Join(source, "docs", "research", "pipe"), 0o644); err != nil {
					t.Skip(err)
				}
			}
			// Check the files Generate would change; reading a FIFO would block.
			manifest, goMod := read(t, filepath.Join(source, "template.json")), read(t, filepath.Join(source, "go.mod"))
			_, err := Generate(source, inPlaceOptions(t))
			want := map[string]string{"nested git": "version-control metadata must be preserved", "named pipe": "non-regular cleanup file"}[kind]
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("got %v, want %q", err, want)
			}
			if read(t, filepath.Join(source, "template.json")) != manifest || read(t, filepath.Join(source, "go.mod")) != goMod {
				t.Fatal("refused cleanup modified the checkout")
			}
			kept := map[string]string{"nested git": "docs/research/notes/.git/HEAD", "named pipe": "docs/research/pipe"}[kind]
			if _, err := os.Lstat(filepath.Join(source, filepath.FromSlash(kept))); err != nil {
				t.Fatalf("%s was removed: %v", kept, err)
			}
		})
	}
}
