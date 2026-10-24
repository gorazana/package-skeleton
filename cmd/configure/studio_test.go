package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The package studio's line-oriented presenter (--ui=plain, --accessible, or a
// redirected terminal) runs the same Collect/Review/Invalid/Done flow as the
// rich presenter. These transcripts drive it against the real template.

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	root, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(file), "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// lines joins answers; an empty string accepts the displayed suggestion.
func lines(answers ...string) string { return strings.Join(answers, "\n") + "\n" }

func studio(t *testing.T, args []string, input string) (int, string, string) {
	t.Helper()
	t.Setenv("CI", "")
	// The command documents running from the template root; relative output
	// suggestions such as ../example are resolved from there.
	t.Chdir(repositoryRoot(t))
	var stdout, stderr bytes.Buffer
	code := runWithInput(append([]string{"--ui=plain"}, args...), repositoryRoot(t), strings.NewReader(input), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestStudioFrameworkPreviewWithDefaults(t *testing.T) {
	// owner, repository, package, description, maintainer, family, delivery,
	// components, native services, publish groups, migrations, ownership,
	// location, then "3" applies the preview.
	code, out, errOut := studio(t, []string{"--dry-run"}, lines("", "", "", "", "", "", "", "", "", "", "", "", "", "3"))
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, errOut, out)
	}
	for _, want := range []string{
		"GORAZANA  /  Package studio",
		"GitHub account or organization [gorazana]",
		"Repository name [example]",
		"Package family [framework]",
		"Default installation and ownership [hybrid]",
		"Optional business examples [commands,database,http]",
		"Native Goravel services used by this package [none]",
		"Resources consumers may publish and own [config,provider,stubs,migrations]",
		"Register example migrations by default? (does not execute them) (y/n) [n]",
		"Allow consumers to adopt the complete source into a local module? (y/n) [n]",
		"Where should the generated package live? [in-place]",
		"Validated package plan",
		"github.com/gorazana/example",
		"in-place; existing Git history preserved",
		"Finish preview — no files will be written",
		"Preview complete. No files changed.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("transcript missing %q", want)
		}
	}
	if strings.Contains(out, "\x1b") {
		t.Fatal("plain presenter emitted terminal control sequences")
	}
}

func TestStudioCreatesAnEmbeddedLibraryCopyAfterConfirmation(t *testing.T) {
	output := filepath.Join(tempDir(t), "ledger")
	// A library forces a copy, so the location question is skipped.
	code, out, errOut := studio(t, nil, lines("acme", "ledger", "", "Ledger maths", "Acme", "library", output, "3"))
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, errOut, out)
	}
	if !strings.Contains(out, "A plain Go library is created in a new folder") || !strings.Contains(out, "Package created") {
		t.Fatalf("transcript: %s", out)
	}
	if strings.Contains(out, "Default installation and ownership") || strings.Contains(out, "Where should the generated package live") {
		t.Fatal("library flow asked framework-only questions")
	}
	module, err := os.ReadFile(filepath.Join(output, "go.mod"))
	if err != nil || !strings.HasPrefix(string(module), "module github.com/acme/ledger\n") {
		t.Fatalf("library module: %q %v", module, err)
	}
	if _, err := os.Stat(filepath.Join(output, "service_provider.go")); !os.IsNotExist(err) {
		t.Fatal("embedded library received a Goravel provider")
	}
}

func TestStudioProfileBranchesAskOnlyRelevantQuestions(t *testing.T) {
	for _, tc := range []struct {
		name     string
		answers  []string
		absent   []string
		expected []string
	}{
		{
			// Embedded delivery publishes nothing; no database means no migration question.
			name:     "embedded tool without database",
			answers:  []string{"", "", "", "", "", "tool", "embedded", "commands", "log,cache", "", "copy", "", "3"},
			absent:   []string{"Resources consumers may publish", "Register example migrations"},
			expected: []string{"Optional business examples [commands]", "tool / embedded", "Host services cache, log", "Write mode new folder"},
		},
		{
			// Application-owned delivery implies ownership, so that question is skipped.
			name:     "application-owned api",
			answers:  []string{"", "", "", "", "", "api", "application-owned", "http", "", "config", "", "3"},
			absent:   []string{"Allow consumers to adopt", "Register example migrations"},
			expected: []string{"Resources consumers may publish and own [config,provider,stubs]", "api / application-owned", "Complete source ownership true"},
		},
		{
			name:     "adapter with no components",
			answers:  []string{"", "", "", "", "", "adapter", "", "none", "", "none", "y", "", "3"},
			absent:   []string{"Register example migrations"},
			expected: []string{"Optional business examples [none]", "Complete source ownership true"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := studio(t, []string{"--dry-run"}, lines(tc.answers...))
			if code != 0 {
				t.Fatalf("exit %d: %s\n%s", code, errOut, out)
			}
			for _, text := range tc.absent {
				if strings.Contains(out, text) {
					t.Errorf("asked irrelevant question %q", text)
				}
			}
			// Summary columns are aligned with variable padding.
			normalized := strings.Join(strings.Fields(out), " ")
			for _, text := range tc.expected {
				if !strings.Contains(normalized, text) {
					t.Errorf("transcript missing %q", text)
				}
			}
		})
	}
}

func TestStudioInvalidPlansAreEditableOrCancellable(t *testing.T) {
	// "main" is reserved by Go, so the dry-run validation rejects the plan.
	invalid := []string{"", "", "main", "", "", "", "", "", "", "", "", "", ""}
	fixed := []string{"", "", "parcel", "", "", "", "", "", "", "", "", "", ""}
	code, out, errOut := studio(t, []string{"--dry-run"}, lines(append(append(invalid, "y"), append(fixed, "2")...)...)+lines(append(fixed, "1")...))
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, errOut, out)
	}
	if !strings.Contains(out, "Cannot apply this configuration: package \"main\" is reserved") || !strings.Contains(out, "Edit your choices? (y/n) [y]") {
		t.Fatalf("invalid plan was not explained: %s", out)
	}
	if strings.Count(out, "Validated package plan") != 2 || !strings.Contains(out, "interaction cancelled") {
		t.Fatalf("edit then cancel: %s", out)
	}
	code, out, _ = studio(t, []string{"--dry-run"}, lines(append(invalid, "n")...))
	if code != 0 || !strings.Contains(out, "interaction cancelled") {
		t.Fatalf("declining to edit must cancel cleanly: %d %s", code, out)
	}
}

func TestStudioCustomModuleIsValidated(t *testing.T) {
	code, out, errOut := studio(t, []string{"--dry-run", "--module", "example.com/team/parcel/v2"}, lines("parcel", "example.com/team/parcel/v2", "", "", "", "", "", "", "", "", "", "", "", "3"))
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, errOut, out)
	}
	if !strings.Contains(out, "enter a complete Go module path") || !strings.Contains(out, "Go package identifier [parcel]") || strings.Contains(out, "GitHub account") {
		t.Fatalf("module validation: %s", out)
	}
}

func TestStudioEndOfInputAndOutputFailuresStopSafely(t *testing.T) {
	code, _, errOut := studio(t, []string{"--dry-run"}, lines("", ""))
	if code != 1 || !strings.Contains(errOut, "input ended before confirmation") {
		t.Fatalf("EOF: %d %s", code, errOut)
	}
	t.Setenv("CI", "")
	var stderr bytes.Buffer
	code = runWithInput([]string{"--ui=plain"}, repositoryRoot(t), strings.NewReader(""), brokenOutput{}, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "closed") {
		t.Fatalf("broken output: %d %s", code, stderr.String())
	}
	code = runWithInput([]string{"--ui=plain"}, tempDir(t), strings.NewReader(""), &bytes.Buffer{}, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "template.json") {
		t.Fatalf("missing template: %d %s", code, stderr.String())
	}
}

type brokenOutput struct{}

func (brokenOutput) Write([]byte) (int, error) { return 0, os.ErrClosed }
