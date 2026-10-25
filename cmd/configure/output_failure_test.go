package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// failingOutput behaves like a terminal that closes exactly when a given
// message is displayed. Configuration must stop with an error and no writes.
type failingOutput struct{ text string }

func (f failingOutput) Write(data []byte) (int, error) {
	if bytes.Contains(data, []byte(f.text)) {
		return 0, errors.New("terminal closed")
	}
	return len(data), nil
}

func TestWizardOutputFailuresStopWithoutWriting(t *testing.T) {
	accept := "acme\n" + strings.Repeat("\n", 5) + "y\n"
	for _, tc := range []struct {
		message string
		args    []string
		input   string
	}{
		{"Configure a Goravel package", nil, accept},
		{"Go package identifier", nil, accept},
		{ownerRequirements, nil, "-bad-\nacme\n" + strings.Repeat("\n", 5) + "y\n"},
		{repositoryRequirements, nil, "acme\nbad/name\n\n\n\n\n\ny\n"},
		{"Please answer yes or no.", nil, "acme\n\n\n\n\nmaybe\n\ny\n"},
		{"Cannot use these answers", nil, "acme\n\nMain\n\n\n\ny\n"},
		{"y configure / n cancel / e edit", nil, accept},
		{"Please answer y (configure)", nil, "acme\n" + strings.Repeat("\n", 5) + "what\ny\n"},
		{"Template paths to remove: ", nil, accept},
		{"Configured package", nil, accept},
		{"Dry run complete", []string{"--dry-run"}, accept},
		{"  README.md\n", []string{"--dry-run"}, accept},
		{"Template paths to remove:\n", []string{"--dry-run"}, accept},
	} {
		t.Run(tc.message, func(t *testing.T) {
			source := wizardFixture(t)
			t.Chdir(source)
			before := snapshotTree(t, source)
			var stderr bytes.Buffer
			code := runWithInput(tc.args, source, strings.NewReader(tc.input), failingOutput{tc.message}, &stderr)
			if code == 0 || !strings.Contains(stderr.String(), "terminal closed") {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
			if tc.message != "Configured package" {
				assertTreeUnchanged(t, source, before)
			}
		})
	}
}

func TestStudioOutputFailuresStopWithoutWriting(t *testing.T) {
	accept := lines("", "", "", "", "", "", "", "", "", "", "", "", "", "3")
	library := func(output string) string { return lines("acme", "ledger", "", "", "", "library", output, "3") }
	for _, tc := range []struct {
		message string
		args    []string
		input   func(string) string
	}{
		{"GORAZANA", []string{"--dry-run"}, func(string) string { return accept }},
		{"Create a Goravel package or Go library.", []string{"--dry-run"}, func(string) string { return accept }},
		{"Please check your choices", []string{"--dry-run"}, func(string) string { return accept }},
		{"Preview finished", []string{"--dry-run"}, func(string) string { return accept }},
		{"These answers cannot be used together", []string{"--dry-run"}, func(string) string {
			return lines("", "", "main", "", "", "", "", "", "", "", "", "", "")
		}},
		{"Go back and change your answers?", []string{"--dry-run"}, func(string) string {
			return lines("", "", "main", "", "", "", "", "", "", "", "", "", "")
		}},
		{"A plain Go library is created", nil, library},
		{"Your package is ready", nil, library},
	} {
		t.Run(tc.message, func(t *testing.T) {
			t.Setenv("CI", "")
			t.Chdir(repositoryRoot(t))
			output := filepath.Join(tempDir(t), "ledger")
			var stderr bytes.Buffer
			code := runWithInput(append([]string{"--ui=plain", "--name", "example"}, tc.args...), repositoryRoot(t), strings.NewReader(tc.input(output)), failingOutput{tc.message}, &stderr)
			if code == 0 || !strings.Contains(stderr.String(), "terminal closed") {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
			if tc.message != "Your package is ready" && exists(output) {
				t.Fatal("output written despite the failure")
			}
		})
	}
}

func exists(name string) bool {
	_, err := os.Lstat(name)
	return err == nil
}
