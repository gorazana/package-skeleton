package scaffold

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const originalModule = "github.com/gorazana/package-skeleton"

// These tests catch output that compiles under the template's identity but breaks
// when consumed as a different module, including a module containing "skeleton".
func TestGenerateProducesAnIndependentCompilablePackage(t *testing.T) {
	source := fixture(t)
	output := filepath.Join(tempDir(t), "generated")
	result, err := Generate(
		source,
		Options{
			Module:         "example.com/acme/skeleton-tools",
			Package:        "parcel",
			Output:         output,
			Description:    "A \"quoted\" description",
			Author:         "A & B",
			WithMigrations: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Module != "example.com/acme/skeleton-tools" || result.Package != "parcel" ||
		result.Provider != "ParcelServiceProvider" || !result.WithMigrations {
		t.Fatalf("incorrect result: %+v", result)
	}
	if len(result.Files) < 6 {
		t.Fatalf("missing generated files: %v", result.Files)
	}
	checks := map[string][]string{
		"go.mod":                        {"module example.com/acme/skeleton-tools"},
		"parcel.go":                     {"package parcel", "ParcelServiceProvider", "PARCEL_ENABLED", "parcel-config", "https://github.com/goravel/package-skeleton", "https://example.com/acme/skeleton-tools"},
		"internal/metadata/metadata.go": {"example.com/acme/skeleton-tools", "\"parcel\"", "ParcelServiceProvider", "WithMigrations = true"},
		"database/migrations/create_parcel_records.go": {"CreateParcelRecords"},
		"README.md":        {"# parcel", "A \"quoted\" description", "A & B", "example.com/acme/skeleton-tools", "https://github.com/spatie/package-skeleton-laravel", "http://127.0.0.1:3000/parcel?name=Ada"},
		"workbench/go.mod": {"example.com/acme/skeleton-tools/workbench", "example.com/acme/skeleton-tools v0.0.0", "replace example.com/acme/skeleton-tools => .."},
	}
	for name, wants := range checks {
		got := read(t, filepath.Join(output, filepath.FromSlash(name)))
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in %s", name, want, got)
			}
		}
	}
	for _, excluded := range []string{"template.json", "README.package.md", "cmd/configure/main.go", "tests/generation/secret", "docs/superpowers/secret", "resources/build/cache", "resources/.git/config", "workbench/.env", "workbench/.env.local", "workbench/database/local.sqlite", "workbench/database/local.sqlite-wal", "workbench/database/local.sqlite-shm", "workbench/database/local.db-journal", "workbench/storage/logs/app.log"} {
		if _, err := os.Lstat(filepath.Join(output, filepath.FromSlash(excluded))); !os.IsNotExist(err) {
			t.Errorf("excluded path emitted: %s (%v)", excluded, err)
		}
	}
	if got := read(t, filepath.Join(output, "workbench/.env.example")); got != "PARCEL_ENABLED=true\n" {
		t.Fatalf("env example: %q", got)
	}
	if got := read(t, filepath.Join(source, "skeleton.go")); !strings.Contains(got, "package skeleton") {
		t.Fatal("source was changed")
	}
	for _, dir := range []string{output, filepath.Join(output, "workbench")} {
		cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "test", "./...")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("generated module does not compile in %s: %v\n%s", dir, err, b)
		}
	}
}

func TestDryRunValidatesWithoutWritingAndUsesManifestDefaults(t *testing.T) {
	source := fixture(t)
	parent := tempDir(t)
	output := filepath.Join(parent, "new")
	result, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if !result.DryRun || result.WithMigrations || result.Description != "A reusable package." || result.Author != "Acme" {
		t.Fatalf("unexpected defaults: %+v", result)
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("dry run wrote files: %v", entries)
	}
	if len(result.Files) == 0 {
		t.Fatal("dry run did not describe files")
	}
}

func TestInvalidMetadataNeverWrites(t *testing.T) {
	cases := []struct{ name, module, pkg, description, author, contains string }{
		{name: "missing module", pkg: "parcel", contains: "module"},
		{name: "module URL", module: "https://example.com/parcel", pkg: "parcel", contains: "module"},
		{name: "module traversal", module: "example.com/../parcel", pkg: "parcel", contains: "module"},
		{name: "module version one", module: "example.com/parcel/v1", pkg: "parcel", contains: "module"},
		{name: "module dotted version", module: "example.com/parcel/v2.1", pkg: "parcel", contains: "module"},
		{name: "module uppercase domain", module: "Example.com/parcel", pkg: "parcel", contains: "module"},
		{name: "module windows reserved", module: "example.com/NUL", pkg: "parcel", contains: "module"},
		{name: "missing package", module: "example.com/parcel", contains: "package"},
		{name: "uppercase package", module: "example.com/parcel", pkg: "Parcel", contains: "package"},
		{name: "package dash", module: "example.com/parcel", pkg: "my-parcel", contains: "package"},
		{name: "keyword", module: "example.com/parcel", pkg: "type", contains: "package"},
		{name: "builtin", module: "example.com/parcel", pkg: "string", contains: "package"},
		{name: "description control", module: "example.com/parcel", pkg: "parcel", description: "hello\nworld", contains: "description"},
		{name: "author control", module: "example.com/parcel", pkg: "parcel", author: "hello\x00world", contains: "author"},
	}
	for _, reserved := range []string{"config", "providers", "migrations", "main", "contracts", "commands", "console", "resources", "installation", "metadata", "foundation", "schema", "database", "log", "route", "validation", "view", "gin", "sqlite", "facades", "stdhttp"} {
		cases = append(cases, struct{ name, module, pkg, description, author, contains string }{name: "reserved " + reserved, module: "example.com/parcel", pkg: reserved, contains: "package"})
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			source := fixture(t)
			parent := tempDir(t)
			output := filepath.Join(parent, "new")
			_, err := Generate(source, Options{Module: tt.module, Package: tt.pkg, Output: output, Description: tt.description, Author: tt.author})
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), tt.contains) {
				t.Fatalf("wanted %s validation error; got %v", tt.contains, err)
			}
			entries, _ := os.ReadDir(parent)
			if len(entries) != 0 {
				t.Fatalf("invalid options wrote files: %v", entries)
			}
		})
	}
}

func TestExistingDestinationsAreNeverOverwritten(t *testing.T) {
	for _, kind := range []string{"empty directory", "directory with data", "file"} {
		t.Run(kind, func(t *testing.T) {
			source := fixture(t)
			output := filepath.Join(tempDir(t), "existing")
			if kind == "file" {
				write(t, output, "keep")
			} else {
				if err := os.Mkdir(output, 0755); err != nil {
					t.Fatal(err)
				}
				if kind == "directory with data" {
					write(t, filepath.Join(output, "keep"), "keep")
				}
			}
			_, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output})
			if err == nil || !strings.Contains(err.Error(), "exist") {
				t.Fatalf("wanted collision error, got %v", err)
			}
			if kind == "file" {
				if read(t, output) != "keep" {
					t.Fatal("existing file changed")
				}
			} else {
				entries, e := os.ReadDir(output)
				if e != nil {
					t.Fatal(e)
				}
				want := 0
				if kind == "directory with data" {
					want = 1
				}
				if len(entries) != want {
					t.Fatal("existing directory changed")
				}
			}
		})
	}
}

func TestRejectsOutputWithinSource(t *testing.T) {
	for _, same := range []bool{false, true} {
		t.Run(map[bool]string{true: "same", false: "child"}[same], func(t *testing.T) {
			source := fixture(t)
			output := source
			if !same {
				output = filepath.Join(source, "generated")
			}
			_, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output})
			if err == nil {
				t.Fatal("accepted output within source")
			}
			if !same {
				if _, e := os.Lstat(output); !os.IsNotExist(e) {
					t.Fatal("created output inside source")
				}
			}
		})
	}
}

func TestRejectsSymlinksBeforePublishing(t *testing.T) {
	for _, kind := range []string{"source", "output parent", "source file", "source directory", "source ancestor", "manifest"} {
		t.Run(kind, func(t *testing.T) {
			source := fixture(t)
			output := filepath.Join(tempDir(t), "new")
			switch kind {
			case "source":
				alias := filepath.Join(tempDir(t), "alias")
				symlink(t, source, alias)
				source = alias
			case "output parent":
				alias := filepath.Join(tempDir(t), "alias")
				symlink(t, filepath.Dir(output), alias)
				output = filepath.Join(alias, "new")
			case "source file":
				target := filepath.Join(tempDir(t), "external.go")
				write(t, target, "package skeleton\n")
				if err := os.Remove(filepath.Join(source, "skeleton.go")); err != nil {
					t.Fatal(err)
				}
				symlink(t, target, filepath.Join(source, "skeleton.go"))
			case "source ancestor":
				if err := os.Rename(filepath.Join(source, "internal"), filepath.Join(source, "alternate")); err != nil {
					t.Fatal(err)
				}
				symlink(t, "alternate", filepath.Join(source, "internal"))
			case "source directory":
				target := tempDir(t)
				symlink(t, target, filepath.Join(source, "resources", "linked"))
			case "manifest":
				target := filepath.Join(tempDir(t), "manifest.json")
				write(t, target, read(t, filepath.Join(source, "template.json")))
				if err := os.Remove(filepath.Join(source, "template.json")); err != nil {
					t.Fatal(err)
				}
				symlink(t, target, filepath.Join(source, "template.json"))
			}
			_, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output})
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "symlink") {
				t.Fatalf("wanted symlink error, got %v", err)
			}
			if _, e := os.Lstat(output); !os.IsNotExist(e) {
				t.Fatalf("published after symlink error: %v", e)
			}
		})
	}
}

func TestRejectsUnsafeManifestAndMalformedGoBeforeWriting(t *testing.T) {
	for _, kind := range []string{"source traversal", "target traversal", "duplicate target", "invalid Go", "unknown field", "missing required"} {
		t.Run(kind, func(t *testing.T) {
			source := fixture(t)
			parent := tempDir(t)
			output := filepath.Join(parent, "new")
			var manifest map[string]any
			if err := json.Unmarshal([]byte(read(t, filepath.Join(source, "template.json"))), &manifest); err != nil {
				t.Fatal(err)
			}
			entries := manifest["entries"].([]any)
			switch kind {
			case "source traversal":
				entries[0].(map[string]any)["source"] = "../escape"
			case "target traversal":
				entries[0].(map[string]any)["target"] = "../escape"
			case "duplicate target":
				entries = append(entries, map[string]any{"source": "README.package.md", "target": "readme.md"})
				manifest["entries"] = entries
			case "invalid Go":
				write(t, filepath.Join(source, "skeleton.go"), "package skeleton\nfunc broken(\n")
			case "unknown field":
				manifest["typo"] = true
			case "missing required":
				if err := os.Remove(filepath.Join(source, "skeleton.go")); err != nil {
					t.Fatal(err)
				}
			}
			b, _ := json.Marshal(manifest)
			write(t, filepath.Join(source, "template.json"), string(b))
			if _, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output}); err == nil {
				t.Fatal("accepted invalid template")
			}
			entriesOnDisk, _ := os.ReadDir(parent)
			if len(entriesOnDisk) != 0 {
				t.Fatalf("invalid template left output: %v", entriesOnDisk)
			}
		})
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	root := tempDir(t)
	manifest := map[string]any{"version": 1, "source": map[string]any{"module": originalModule, "package": "skeleton", "provider": "SkeletonServiceProvider"}, "defaults": map[string]any{"description": "A reusable package.", "author": "Acme"}, "entries": []any{
		map[string]any{"source": "go.mod"}, map[string]any{"source": "skeleton.go"}, map[string]any{"source": "internal/metadata"}, map[string]any{"source": "database"}, map[string]any{"source": "resources"}, map[string]any{"source": "workbench"}, map[string]any{"source": "README.package.md", "target": "README.md"},
	}}
	b, _ := json.Marshal(manifest)
	write(t, filepath.Join(root, "template.json"), string(b))
	files := map[string]string{
		"go.mod":                        "module " + originalModule + "\n\ngo 1.25.0\n",
		"skeleton.go":                   "package skeleton\n\nimport \"" + originalModule + "/internal/metadata\"\n\ntype SkeletonServiceProvider struct{}\nconst Environment = \"SKELETON_ENABLED\"\nconst Tag = \"skeleton-config\"\nconst UpstreamURL = \"https://github.com/goravel/package-skeleton\"\nconst PackageURL = \"https://" + originalModule + "\"\nfunc Name() string { return metadata.Name }\n",
		"internal/metadata/metadata.go": "package metadata\n\nconst (\n Module = \"" + originalModule + "\"\n Name = \"skeleton\"\n Provider = \"SkeletonServiceProvider\"\n WithMigrations = false\n)\n",
		"database/migrations/create_skeleton_records.go": "package migrations\n\ntype CreateSkeletonRecords struct{}\n",
		"resources/greeting.stub":                        "Hello, {{ .Name }}!\n",
		"resources/build/cache":                          "skip",
		"resources/.git/config":                          "skip",
		"workbench/go.mod":                               "module " + originalModule + "/workbench\n\ngo 1.25.0\n\nrequire " + originalModule + " v0.0.0\n\nreplace " + originalModule + " => ..\n",
		"workbench/main.go":                              "package main\n\nimport skeleton \"" + originalModule + "\"\nfunc main() { _ = skeleton.SkeletonServiceProvider{} }\n",
		"workbench/.env":                                 "skip",
		"workbench/.env.local":                           "skip",
		"workbench/.env.example":                         "SKELETON_ENABLED=true\n",
		"workbench/database/local.sqlite":                "skip",
		"workbench/database/local.sqlite-wal":            "skip",
		"workbench/database/local.sqlite-shm":            "skip",
		"workbench/database/local.db-journal":            "skip",
		"workbench/storage/logs/app.log":                 "skip",
		"README.package.md":                              "# {{PACKAGE}}\n\n{{DESCRIPTION}}\nBy {{AUTHOR}}\nModule: {{MODULE}}\nProvider: {{PROVIDER}}\nSee https://github.com/spatie/package-skeleton-laravel\nTry http://127.0.0.1:3000/skeleton?name=Ada\n",
		"cmd/configure/main.go":                          "skip",
		"tests/generation/secret":                        "skip",
		"docs/superpowers/secret":                        "skip",
	}
	for name, data := range files {
		write(t, filepath.Join(root, filepath.FromSlash(name)), data)
	}
	return root
}
func write(t *testing.T, name, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}
func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func symlink(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func TestMajorVersionModuleKeepsWorkbenchRequirementValid(t *testing.T) {
	source := fixture(t)
	output := filepath.Join(tempDir(t), "parcel")
	if _, err := Generate(source, Options{Module: "example.com/acme/parcel/v2", Package: "parcel", Output: output}); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "test", "./...")
	cmd.Dir = filepath.Join(output, "workbench")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("major version workbench fails: %v\n%s", err, b)
	}
}

// Resolve the operating system's temporary-directory ancestors (for example
// macOS /var) before testing the generator's deliberate symlink prohibition.
func tempDir(t *testing.T) string {
	t.Helper()
	directory, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return directory
}
