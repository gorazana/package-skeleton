package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestHelpSucceedsWithoutMetadata(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, tempDir(t), &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d, error=%s", code, &stderr)
	}
	for _, flag := range []string{"owner", "name", "yes", "module", "package", "output", "description", "author", "with-migrations", "dry-run", "interactive", "in-place"} {
		if !strings.Contains(stdout.String(), flag) {
			t.Errorf("help omits %s", flag)
		}
	}
}

func TestCLIRejectsUnknownFlagsAndPositionalArguments(t *testing.T) {
	for _, args := range [][]string{{"--unknown"}, {"unexpected"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(args, tempDir(t), &stdout, &stderr); code == 0 {
				t.Fatal("invalid command accepted")
			}
			if stderr.Len() == 0 {
				t.Fatal("missing actionable error")
			}
		})
	}
}

func TestPartialFlagsStartTheWizard(t *testing.T) {
	source := wizardFixture(t)
	before := snapshotTree(t, source)
	code, stdout, stderr := runTranscript(t, []string{"--dry-run"}, source, "acme\n"+strings.Repeat("\n", 5)+"y\n")
	if code != 0 || !strings.Contains(stdout, "GitHub username or organization") || !strings.Contains(stdout, "Dry run complete") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertTreeUnchanged(t, source, before)
}

func TestNoArgumentsOffersDefaultsAndConfiguresOnlyAfterConfirmation(t *testing.T) {
	source := wizardFixture(t)
	code, stdout, stderr := runTranscript(t, nil, source, "acme\n"+strings.Repeat("\n", 5)+"y\n")
	if code != 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	for _, suggestion := range []string{
		"GitHub username or organization:", "Repository name [goravel-example]",
		"Go package identifier [example]",
		"Description [Package defaults]", "Author [Package contributors]", "[y/N]",
		"Apply changes? [y/N/e]", "y configure", "n cancel", "e edit", "Configured package", source,
		"Module: github.com/acme/goravel-example", "Provider: example.ServiceProvider", "Facade: facades.Example()",
		"go run -C workbench ./cmd/workbench serve",
	} {
		if !strings.Contains(stdout, suggestion) {
			t.Errorf("missing %q in %s", suggestion, stdout)
		}
	}
	for _, omitted := range []string{"Output directory [", "Go module path [", "your-org", "template.json", "README.package.md", "cmd/configure/main.go"} {
		if strings.Contains(stdout, omitted) {
			t.Errorf("ordinary wizard includes unnecessary or misleading detail %q: %s", omitted, stdout)
		}
	}
	assertGenerated(t, source, "github.com/acme/goravel-example", "example", false)
	for _, removed := range []string{"template.json", "README.package.md", "cmd/configure/main.go"} {
		if _, err := os.Lstat(filepath.Join(source, filepath.FromSlash(removed))); !os.IsNotExist(err) {
			t.Errorf("template-only file %s was not removed: %v", removed, err)
		}
	}
	assertNoGeneratedFiles(t, source)
}

func TestNoArgumentsEOFDoesNotCreateFiles(t *testing.T) {
	source := wizardFixture(t)
	before := snapshotTree(t, source)
	code, stdout, stderr := runTranscript(t, nil, source, "")
	if code == 0 || !strings.Contains(stdout, "GitHub username or organization") || !strings.Contains(stderr, "end of input") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertNoGeneratedFiles(t, source)
	assertTreeUnchanged(t, source, before)
}

func wizardFixture(t *testing.T) string {
	t.Helper()
	source := filepath.Join(tempDir(t), "goravel-package-skeleton")
	files := map[string]string{
		"template.json":                 `{"version":1,"source":{"module":"example.com/acme/skeleton","package":"skeleton","provider":"SkeletonServiceProvider"},"defaults":{"description":"Package defaults","author":"Package contributors"},"entries":[{"source":"internal/metadata"},{"source":"README.package.md","target":"README.md"}],"cleanup":["README.md","README.package.md","template.json","cmd/configure"]}`,
		"internal/metadata/metadata.go": "package metadata\nconst (Module = \"example.com/acme/skeleton\"; Name = \"skeleton\"; Provider = \"SkeletonServiceProvider\"; WithMigrations = false)\n",
		"README.md":                     "# Template-only README\n",
		"README.package.md":             "# skeleton\n{{DESCRIPTION}}\n{{AUTHOR}}\n",
		"cmd/configure/main.go":         "package main\nfunc main() {}\n",
	}
	for name, data := range files {
		full := filepath.Join(source, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return source
}

func snapshotTree(t *testing.T, source string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	if err := filepath.WalkDir(source, func(name string, item fs.DirEntry, err error) error {
		if err != nil || item.IsDir() {
			return err
		}
		data, err := os.ReadFile(name)
		if err == nil {
			files[name] = string(data)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return files
}

func assertTreeUnchanged(t *testing.T, source string, before map[string]string) {
	t.Helper()
	if after := snapshotTree(t, source); !reflect.DeepEqual(after, before) {
		t.Fatalf("source changed before confirmation: before=%v after=%v", before, after)
	}
}

func runTranscript(t *testing.T, args []string, source, input string) (int, string, string) {
	t.Helper()
	t.Chdir(source)
	var stdout, stderr bytes.Buffer
	code := runWithInput(args, source, strings.NewReader(input), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func assertGenerated(t *testing.T, output, module, name string, migrations bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(output, "internal", "metadata", "metadata.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"` + module + `"`, `"` + name + `"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("metadata omits %s: %s", want, data)
		}
	}
	if got := strings.Contains(string(data), "WithMigrations = true"); got != migrations {
		t.Errorf("migrations=%t, want %t: %s", got, migrations, data)
	}
}

func assertNoGeneratedFiles(t *testing.T, source string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(source) {
		t.Fatalf("unexpected files created: %v", entries)
	}
}

func TestCLIDryRunReturnsStructuredResultWithoutCreatingOutput(t *testing.T) {
	source := tempDir(t)
	output := filepath.Join(tempDir(t), "parcel")
	files := map[string]string{
		"template.json":                 `{"version":1,"source":{"module":"example.com/acme/skeleton","package":"skeleton","provider":"SkeletonServiceProvider"},"defaults":{"description":"Package defaults","author":"Acme"},"entries":[{"source":"internal/metadata"}]}`,
		"internal/metadata/metadata.go": "package metadata\nconst (Module = \"example.com/acme/skeleton\"; Name = \"skeleton\"; Provider = \"SkeletonServiceProvider\"; WithMigrations = false)\n",
	}
	for name, data := range files {
		full := filepath.Join(source, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	args := []string{"--module", "example.com/acme/parcel", "--package", "parcel", "--output", output, "--with-migrations", "--dry-run"}
	if code := run(args, source, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d, error=%s", code, &stderr)
	}
	var result struct {
		Module         string   `json:"module"`
		Package        string   `json:"package"`
		DryRun         bool     `json:"dry_run"`
		WithMigrations bool     `json:"with_migrations"`
		Files          []string `json:"files"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("result is not JSON: %v\n%s", err, &stdout)
	}
	if result.Module != "example.com/acme/parcel" || result.Package != "parcel" || !result.DryRun || !result.WithMigrations || len(result.Files) != 1 {
		t.Fatalf("wrong result: %+v", result)
	}
	if _, err := os.Lstat(output); !os.IsNotExist(err) {
		t.Fatalf("dry run created output: %v", err)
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
