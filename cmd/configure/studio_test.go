package main

import (
	"bytes"
	"os"
	"os/exec"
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
	// Pin the suggested name: by default it follows the checkout folder.
	if !strings.Contains(strings.Join(args, " "), "--module") {
		args = append([]string{"--name", "example"}, args...)
	}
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
	if !strings.HasPrefix(out, "\nGORAZANA · Package studio\n") {
		t.Fatalf("the studio must start on a separated block: %q", out[:min(len(out), 80)])
	}
	for _, want := range []string{
		"Review before writing.",
		"Step 1 of 4 · Name your package.",
		"Step 2 of 4 · Describe it.",
		"Used in github.com/owner/name. No repository is created.",
		"GitHub owner [gorazana]",
		"Package name [example]",
		"Go package name [example]",
		"Step 3 of 4 · Choose your starting code.",
		"1. Goravel package (recommended)",
		"Full Goravel starter with a test app",
		"2. Plain Go library (library)",
		"Standalone Go code; no Goravel required",
		"What kind of package is this? [framework]",
		"How should apps install it? [hybrid]",
		"Include examples [commands,database,http]",
		"Which Goravel services will your package use? [none]",
		"Leave empty if unsure",
		"Which files may apps copy and customise? [config,provider,stubs,migrations]",
		"Enable example migrations by default? (y/n) [n]",
		"Runs when the app runs its migrations. Setup runs none.",
		"Allow full-source copying? (y/n) [n]",
		"Where should your package be created? [in-place]",
		"Please check your choices",
		"github.com/gorazana/example",
		"This folder; Git history kept",
		"none — setup never runs migrations",
		"Finish the preview (nothing is written)",
		"Preview finished. No files were changed.",
	} {
		if !strings.Contains(strings.Join(strings.Fields(out), " "), want) {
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
	if !strings.Contains(out, "A plain Go library is created in a new folder") || !strings.Contains(out, "Your package is ready") || !strings.Contains(out, "run make test") {
		t.Fatalf("transcript: %s", out)
	}
	if strings.Contains(out, "How should apps install it?") || strings.Contains(out, "Where should your package be created?") {
		t.Fatal("library flow asked framework-only questions")
	}
	module, err := os.ReadFile(filepath.Join(output, "go.mod"))
	if err != nil || !strings.HasPrefix(string(module), "module github.com/acme/ledger\n") {
		t.Fatalf("library module: %q %v", module, err)
	}
	if _, err := os.Stat(filepath.Join(output, "skeleton_service_provider.go")); !os.IsNotExist(err) {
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
			absent:   []string{"Which files may apps copy", "Enable example migrations"},
			expected: []string{"Include examples [commands]", "Package type Developer tool", "Installed as Go dependency only", "Goravel services used cache, log", "Mode New folder"},
		},
		{
			// Application-owned delivery implies ownership, so that question is skipped.
			name:     "application-owned api",
			answers:  []string{"", "", "", "", "", "api", "application-owned", "http", "", "config", "", "3"},
			absent:   []string{"Allow full-source copying", "Enable example migrations"},
			expected: []string{"Which files may apps copy and customise? [config,provider,stubs]", "Package type Web API", "App-owned source", "Apps may take over code yes"},
		},
		{
			name:     "adapter with no components",
			answers:  []string{"", "", "", "", "", "adapter", "", "none", "", "none", "y", "", "3"},
			absent:   []string{"Enable example migrations"},
			expected: []string{"Include examples [none]", "Example code none", "Apps may take over code yes"},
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
	if !strings.Contains(out, "These answers cannot be used together: package \"main\" is reserved") || !strings.Contains(out, "Go back and change your answers? (y/n) [y]") {
		t.Fatalf("invalid plan was not explained: %s", out)
	}
	if strings.Count(out, "Please check your choices") != 2 || !strings.Contains(out, "interaction cancelled") {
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
	if !strings.Contains(out, "enter a complete Go module path") || !strings.Contains(out, "Go package name [parcel]") || strings.Contains(out, "GitHub account") {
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

// exportTemplate copies the tracked template files into a folder with the
// given name, as `git clone ... <name>` would.
func exportTemplate(t *testing.T, name string) string {
	t.Helper()
	for _, tool := range []string{"git", "bash", "tar", "xargs"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is required to export the template: %v", tool, err)
		}
	}
	target := filepath.Join(tempDir(t), name)
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	export := exec.Command("bash", "-c", `git ls-files -z | xargs -0 tar -cf - | tar -xf - -C "$0"`, target)
	export.Dir = repositoryRoot(t)
	if out, err := export.CombinedOutput(); err != nil {
		t.Fatalf("export template: %v\n%s", err, out)
	}
	return target
}

// The user's documented flow: git clone ... my-package && go run ./cmd/configure.
// Suggestions follow the folder name; an unrenamed clone suggests "example".
func TestStudioSuggestsNamesFromTheClonedFolder(t *testing.T) {
	for folder, want := range map[string][]string{
		"my-package":       {"Package name [my-package]", "Go package name [my_package]", "github.com/gorazana/my-package"},
		"package-skeleton": {"Package name [example]", "Go package name [example]", "github.com/gorazana/example"},
	} {
		t.Run(folder, func(t *testing.T) {
			source := exportTemplate(t, folder)
			t.Setenv("CI", "")
			t.Chdir(source)
			var stdout, stderr bytes.Buffer
			input := lines("", "", "", "", "", "", "", "", "", "", "", "", "", "3")
			if code := runWithInput([]string{"--ui=plain", "--dry-run"}, source, strings.NewReader(input), &stdout, &stderr); code != 0 {
				t.Fatalf("exit %d: %s\n%s", code, stderr.String(), stdout.String())
			}
			for _, text := range want {
				if !strings.Contains(stdout.String(), text) {
					t.Errorf("missing %q", text)
				}
			}
		})
	}
}

func TestStudioReviewShowsMigrationDefaultAndRemovalCount(t *testing.T) {
	code, out, errOut := studio(t, []string{"--dry-run"}, lines("", "", "", "", "", "", "", "", "", "", "y", "", "", "3"))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	review := strings.SplitN(out, "Please check your choices", 2)
	if len(review) != 2 {
		t.Fatal("review missing")
	}
	text := strings.Join(strings.Fields(review[1]), " ")
	for _, want := range []string{"Example migrations enabled by default", "Template paths to remove", "setup never runs migrations"} {
		if !strings.Contains(text, want) {
			t.Errorf("review omitted %q: %s", want, text)
		}
	}
	if strings.Contains(text, "(recommended)") || strings.Contains(text, "(framework)") {
		t.Errorf("review repeats menu metadata: %s", text)
	}
}
