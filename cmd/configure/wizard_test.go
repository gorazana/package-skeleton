package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRepositoryNameDerivesEditableSuggestions(t *testing.T) {
	for _, tc := range []struct{ repository, identifier string }{
		{"goravel-parcel", "parcel"},
		{"Goravel-Payment.Tools", "payment_tools"},
		{"123-tools", "pkg_123_tools"},
	} {
		t.Run(tc.repository, func(t *testing.T) {
			source := wizardFixture(t)
			code, stdout, stderr := runTranscript(t, nil, source, "acme\n"+tc.repository+"\n"+strings.Repeat("\n", 4)+"configure\n")
			if code != 0 {
				t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
			}
			assertGenerated(t, source, "github.com/acme/"+tc.repository, tc.identifier, false)
			assertNoGeneratedFiles(t, source)
		})
	}
}

func TestInteractiveFlagsAreEditableDefaults(t *testing.T) {
	source := wizardFixture(t)
	original := filepath.Join(filepath.Dir(source), "original")
	output := filepath.Join(filepath.Dir(source), "invoice tools $(example) 'draft'")
	args := []string{"--interactive", "--module", "example.com/old/goravel-parcel/v2", "--package", "parcel", "--output", original, "--description", "Old description", "--author", "Old author", "--with-migrations"}
	answers := []string{"example.com/company/invoice", "invoices", output, "Invoice package", "Invoice team", "no", "create"}
	code, stdout, stderr := runTranscript(t, args, source, strings.Join(answers, "\n")+"\n")
	if code != 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	for _, suggestion := range []string{"Go module path [example.com/old/goravel-parcel/v2]", "Go package identifier [parcel]", "Output directory [" + original + "]", "Description [Old description]", "Author [Old author]", "[Y/n]"} {
		if !strings.Contains(stdout, suggestion) {
			t.Errorf("missing editable flag default %q in %s", suggestion, stdout)
		}
	}
	assertGenerated(t, output, "example.com/company/invoice", "invoices", false)
	readme, err := os.ReadFile(filepath.Join(output, "README.md"))
	if err != nil || !strings.Contains(string(readme), "Invoice package\nInvoice team") {
		t.Fatalf("description/author overrides were not generated: %s, %v", readme, err)
	}
	if !strings.Contains(stdout, output) || strings.Contains(stdout, "cd "+output) {
		t.Fatalf("next steps omit the output or render it as an unsafe shell command: %s", stdout)
	}
	if _, err := os.Lstat(original); !os.IsNotExist(err) {
		t.Fatalf("original flag destination was created: %v", err)
	}
}

func TestInteractiveFlagsCanAllBeAccepted(t *testing.T) {
	source := wizardFixture(t)
	output := filepath.Join(filepath.Dir(source), "parcel")
	args := []string{"--interactive", "--module", "example.com/acme/parcel", "--package", "parcel", "--output", output, "--description", "Parcel service", "--author", "Team", "--with-migrations"}
	code, stdout, stderr := runTranscript(t, args, source, strings.Repeat("\n", 6)+"create\n")
	if code != 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, output, "example.com/acme/parcel", "parcel", true)
	if !strings.Contains(stdout, "Description: Parcel service") || !strings.Contains(stdout, "Author: Team") {
		t.Fatalf("metadata flags were not preserved: %s", stdout)
	}
}

func TestMigrationsRequireAValidYesOrNoAnswer(t *testing.T) {
	source := wizardFixture(t)
	code, stdout, stderr := runTranscript(t, nil, source, "acme\n"+strings.Repeat("\n", 4)+"perhaps\nyes\nconfigure\n")
	if code != 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "Please answer yes or no") {
		t.Fatalf("invalid migration answer was not explained: %s", stdout)
	}
	assertGenerated(t, source, "github.com/acme/goravel-example", "example", true)
}

func TestEditUpdatesDerivedSuggestionsWithoutCreatingFirstChoice(t *testing.T) {
	source := wizardFixture(t)
	input := "acme\ngoravel-first\n" + strings.Repeat("\n", 4) + "edit\n\ngoravel-final\n" + strings.Repeat("\n", 4) + "y\n"
	code, stdout, stderr := runTranscript(t, nil, source, input)
	if code != 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, source, "github.com/acme/goravel-final", "final", false)
	if _, err := os.Lstat(filepath.Join(filepath.Dir(source), "goravel-first")); !os.IsNotExist(err) {
		t.Fatalf("first choice was created before editing: %v", err)
	}
}

func TestInvalidMetadataCanBeCorrectedUsingGeneratorValidation(t *testing.T) {
	for _, tc := range []struct {
		name, invalid, corrected, message string
		field                             int
		args                              []string
		questions                         int
	}{
		{"module", "https://example.com/parcel", "example.com/acme/parcel", "without a URL scheme", 0, []string{"--module", "example.com/acme/parcel"}, 5},
		{"package", "config", "parcel", "reserved for generated imports", 2, nil, 6},
		{"description", "bad\x1btext", "Good description", "without control characters", 3, nil, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := wizardFixture(t)
			first, second := make([]string, tc.questions), make([]string, tc.questions)
			if tc.args == nil {
				first[0] = "acme"
			}
			first[tc.field], second[tc.field] = tc.invalid, tc.corrected
			input := strings.Join(first, "\n") + "\n" + strings.Join(second, "\n") + "\nconfigure\n"
			code, stdout, stderr := runTranscript(t, tc.args, source, input)
			if code != 0 || !strings.Contains(stdout, tc.message) {
				t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
			}
			if _, err := os.Stat(filepath.Join(source, "README.md")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRepositoryRejectsTraversalBeforeDerivingPaths(t *testing.T) {
	source := wizardFixture(t)
	input := "acme\n../escape\ngoravel-safe\n" + strings.Repeat("\n", 4) + "configure\n"
	code, stdout, stderr := runTranscript(t, nil, source, input)
	if code != 0 || !strings.Contains(stdout, "Repository name must") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, source, "github.com/acme/goravel-safe", "safe", false)
}

func TestCancellationAndEOFNeverCreateFiles(t *testing.T) {
	for _, tc := range []struct {
		name, input, message string
		wantCode             int
	}{
		{"single-letter no", "acme\n" + strings.Repeat("\n", 5) + "n\n", "Cancelled; no files were changed.", 0},
		{"whole-word no", "acme\n" + strings.Repeat("\n", 5) + "no\n", "Cancelled; no files were changed.", 0},
		{"cancel at summary", "acme\n" + strings.Repeat("\n", 5) + "cancel\n", "Cancelled", 0},
		{"default cancels", "acme\n" + strings.Repeat("\n", 6), "Cancelled", 0},
		{"cancel at question", "parcel\n:cancel\n", "Cancelled", 0},
		{"EOF mid-question", "parcel\n", "end of input", 1},
		{"EOF at confirmation", "acme\n" + strings.Repeat("\n", 5), "end of input", 1},
		{"unterminated confirmation", "acme\n" + strings.Repeat("\n", 5) + "configure", "end of input", 1},
		{"interrupt character", "acme\n" + strings.Repeat("\n", 5) + "\x03\n", "Interrupted", 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := wizardFixture(t)
			before := snapshotTree(t, source)
			code, stdout, stderr := runTranscript(t, nil, source, tc.input)
			if code != tc.wantCode || !strings.Contains(stdout+stderr, tc.message) {
				t.Fatalf("exit=%d (want %d), error=%s, output=%s", code, tc.wantCode, stderr, stdout)
			}
			assertNoGeneratedFiles(t, source)
			assertTreeUnchanged(t, source, before)
		})
	}
}

func TestInteractiveDryRunNeverCreatesFiles(t *testing.T) {
	source := wizardFixture(t)
	before := snapshotTree(t, source)
	input := "acme\n" + strings.Repeat("\n", 5) + "preview\n"
	code, stdout, stderr := runTranscript(t, []string{"--interactive", "--dry-run"}, source, input)
	if code != 0 || !strings.Contains(stdout, "Dry run complete") || strings.Contains(stdout, "Created package") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "Apply changes? [y/N/e]") || !strings.Contains(stdout, "internal/metadata/metadata.go") {
		t.Fatalf("dry run did not preview planned files: %s", stdout)
	}
	assertNoGeneratedFiles(t, source)
	assertTreeUnchanged(t, source, before)
}

func TestWizardAcceptsCRLFInput(t *testing.T) {
	source := wizardFixture(t)
	code, stdout, stderr := runTranscript(t, nil, source, "acme\r\n"+strings.Repeat("\r\n", 5)+"configure\r\n")
	if code != 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, source, "github.com/acme/goravel-example", "example", false)
}

func TestNoWritesBeforeExplicitConfirmation(t *testing.T) {
	source := wizardFixture(t)
	before := snapshotTree(t, source)
	t.Chdir(source)
	var stdout, stderr bytes.Buffer
	reader := &confirmationReader{before: strings.NewReader("acme\n" + strings.Repeat("\n", 5)), after: strings.NewReader("configure\n"), check: func() {
		assertNoGeneratedFiles(t, source)
		assertTreeUnchanged(t, source, before)
		if !strings.Contains(stdout.String(), "Apply changes? [y/N/e]") {
			t.Fatalf("confirmation input requested without a summary: %s", &stdout)
		}
	}}
	if code := runWithInput(nil, source, reader, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, &stderr, &stdout)
	}
	if !reader.checked {
		t.Fatal("confirmation check was not reached")
	}
	assertGenerated(t, source, "github.com/acme/goravel-example", "example", false)
}

func TestSourceDirectorySuggestsRepositoryWithoutRenamingIt(t *testing.T) {
	source := wizardFixture(t)
	renamed := filepath.Join(filepath.Dir(source), "goravel-shipping")
	if err := os.Rename(source, renamed); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runTranscript(t, nil, renamed, "acme\n"+strings.Repeat("\n", 5)+"configure\n")
	if code != 0 || !strings.Contains(stdout, "Repository name [goravel-shipping]") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, renamed, "github.com/acme/goravel-shipping", "shipping", false)
}

func TestInvalidCopyDestinationCanBeCorrected(t *testing.T) {
	source := wizardFixture(t)
	before := snapshotTree(t, source)
	input := "acme\n" + strings.Repeat("\n", 6) + strings.Repeat("\n", 3) + "../parcel\n" + strings.Repeat("\n", 3) + "create\n"
	code, stdout, stderr := runTranscript(t, []string{"--interactive", "--output", "."}, source, input)
	if code != 0 || !strings.Contains(stdout, "outside the source directory") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, filepath.Join(filepath.Dir(source), "parcel"), "github.com/acme/goravel-example", "example", false)
	assertTreeUnchanged(t, source, before)
}

func TestFlagOnlyInPlaceReturnsJSONAndNeedsAnExplicitFlag(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want int
	}{
		{"explicit in place", []string{"--in-place", "--module", "example.com/acme/parcel", "--package", "parcel", "--dry-run"}, 0},
		{"missing destination", []string{"--module", "example.com/acme/parcel", "--package", "parcel"}, 1},
		{"conflicting modes", []string{"--in-place", "--output", "../parcel"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := wizardFixture(t)
			before := snapshotTree(t, source)
			code, stdout, stderr := runTranscript(t, tc.args, source, "")
			if code != tc.want {
				t.Fatalf("exit=%d (want %d), error=%s, output=%s", code, tc.want, stderr, stdout)
			}
			if tc.want == 0 {
				var result struct {
					InPlace bool     `json:"in_place"`
					Output  string   `json:"output"`
					Removed []string `json:"removed"`
				}
				if err := json.Unmarshal([]byte(stdout), &result); err != nil || !result.InPlace || result.Output != source || len(result.Removed) == 0 {
					t.Fatalf("invalid in-place JSON result: %+v, %v, %s", result, err, stdout)
				}
			}
			assertNoGeneratedFiles(t, source)
			assertTreeUnchanged(t, source, before)
		})
	}
}

func TestUnknownConfirmationChoiceIsCorrectable(t *testing.T) {
	source := wizardFixture(t)
	code, stdout, stderr := runTranscript(t, nil, source, "acme\n"+strings.Repeat("\n", 5)+"later\nconfigure\n")
	if code != 0 || !strings.Contains(stdout, "Please answer y (configure), n (cancel), or e (edit)") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, source, "github.com/acme/goravel-example", "example", false)
}

func TestContextInterruptStopsBlockedConfirmationWithoutChangingFiles(t *testing.T) {
	source := wizardFixture(t)
	t.Chdir(source)
	before := snapshotTree(t, source)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	input, writer := io.Pipe()
	defer input.Close()
	defer writer.Close()
	blocked := &observedReader{input: input, started: make(chan struct{})}
	reader := io.MultiReader(strings.NewReader("acme\n"+strings.Repeat("\n", 5)), blocked)
	var stdout, stderr bytes.Buffer
	done := make(chan int, 1)
	go func() { done <- runWithContext(ctx, nil, source, reader, &stdout, &stderr) }()
	select {
	case <-blocked.started:
	case <-time.After(3 * time.Second):
		t.Fatal("wizard never reached the blocking confirmation read")
	}
	cancel()
	select {
	case code := <-done:
		if code != 130 || !strings.Contains(stderr.String(), "Interrupted") {
			t.Fatalf("exit=%d, error=%s, output=%s", code, &stderr, &stdout)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("wizard did not stop after its context was cancelled")
	}
	if !strings.Contains(stdout.String(), "Apply changes? [y/N/e]") {
		t.Fatalf("interrupt happened before confirmation: %s", &stdout)
	}
	assertTreeUnchanged(t, source, before)
	assertNoGeneratedFiles(t, source)
}

func TestFailedSummaryWriteDoesNotChangeFiles(t *testing.T) {
	source := wizardFixture(t)
	t.Chdir(source)
	before := snapshotTree(t, source)
	var stderr bytes.Buffer
	stdout := &failedSummaryWriter{}
	input := strings.NewReader("acme\n" + strings.Repeat("\n", 5) + "configure\n")
	if code := runWithInput(nil, source, input, stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "output closed") {
		t.Fatalf("exit=%d, error=%s", code, &stderr)
	}
	assertTreeUnchanged(t, source, before)
	assertNoGeneratedFiles(t, source)
}

func TestCanceledScriptedInitializationDoesNotChangeFiles(t *testing.T) {
	source := wizardFixture(t)
	before := snapshotTree(t, source)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stdout, stderr bytes.Buffer
	args := []string{"--in-place", "--module", "example.com/acme/parcel", "--package", "parcel"}
	code := runWithContext(ctx, args, source, strings.NewReader(""), &stdout, &stderr)
	if code != 130 || !strings.Contains(stderr.String(), "Interrupted") {
		t.Errorf("exit=%d, error=%s, output=%s", code, &stderr, &stdout)
	}
	assertTreeUnchanged(t, source, before)
}

type observedReader struct {
	input   io.Reader
	started chan struct{}
}

func (r *observedReader) Read(data []byte) (int, error) {
	close(r.started)
	return r.input.Read(data)
}

type failedSummaryWriter struct{}

func (*failedSummaryWriter) Write(data []byte) (int, error) {
	if bytes.Contains(data, []byte("Package summary")) {
		return 0, errors.New("output closed")
	}
	return len(data), nil
}

type confirmationReader struct {
	before, after io.Reader
	check         func()
	checked       bool
}

func (r *confirmationReader) Read(data []byte) (int, error) {
	if !r.checked {
		n, err := r.before.Read(data)
		if err != io.EOF {
			return n, err
		}
		r.check()
		r.checked = true
	}
	return r.after.Read(data)
}
