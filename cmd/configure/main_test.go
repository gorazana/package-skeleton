package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpSucceedsWithoutMetadata(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, tempDir(t), &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d, error=%s", code, &stderr)
	}
	for _, flag := range []string{"module", "package", "output", "description", "author", "with-migrations", "dry-run"} {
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

func TestCLIReportsMissingRequiredMetadata(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, tempDir(t), &stdout, &stderr); code == 0 {
		t.Fatal("missing flags accepted")
	}
	if !strings.Contains(stderr.String(), "module") {
		t.Fatalf("unexpected error: %s", &stderr)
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
