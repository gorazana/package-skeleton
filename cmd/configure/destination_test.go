package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorazana/package-skeleton/internal/terminal"
)

func TestDestinationPathExplainsInvalidLocations(t *testing.T) {
	root := tempDir(t)
	source := filepath.Join(root, "template")
	if err := os.Mkdir(source, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(source)
	existing := filepath.Join(root, "existing")
	if err := os.Mkdir(existing, 0755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, input, message string }{
		{"existing", existing, "already exists"},
		{"template", ".", "outside this template"},
		{"inside template", "billing", "outside this template"},
		{"missing parent", filepath.Join(root, "missing", "billing"), filepath.Join(root, "missing")},
		{"empty", "", "Enter a path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := destinationPath(source, tc.input); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("error = %v, want %q", err, tc.message)
			}
		})
	}
	path, err := destinationPath(source, filepath.Join("..", "billing team"))
	if err != nil || path != filepath.Join(root, "billing team") {
		t.Fatalf("resolved %q: %v", path, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("validation created destination: %v", err)
	}
}

func TestDestinationQuestionRetriesOnlyPathAndPreviewsWithoutCreating(t *testing.T) {
	root := tempDir(t)
	source := filepath.Join(root, "template")
	if err := os.Mkdir(source, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(source)
	input := strings.Join([]string{".", filepath.Join(root, "missing", "billing"), filepath.Join("..", "billing team")}, "\n") + "\n"
	var output bytes.Buffer
	p := &formPresenter{UI: terminal.New(strings.NewReader(input), &output, terminal.Policy{Mode: terminal.Plain})}
	value, err := p.destination(context.Background(), source, filepath.Join("..", "billing"))
	expected := filepath.Join(root, "billing team")
	if err != nil || value != expected {
		t.Fatalf("destination %q: %v; output %s", value, err, &output)
	}
	text := output.String()
	for _, want := range []string{"Setup creates this folder after confirmation.", "outside this template", "Parent folder does not exist", "New package folder path", "Folder to create"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q: %s", want, text)
		}
	}
	if count := strings.Count(text, "New package folder path ["); count != 3 {
		t.Fatalf("path was not retried in place: %s", text)
	}
	if !strings.Contains(strings.ReplaceAll(text, "\n    ", ""), expected) {
		t.Errorf("resolved preview missing: %s", text)
	}
	if _, err := os.Stat(expected); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("prompt wrote files: %v", err)
	}
}

func TestDestinationCancellationAndPreviewOutputFailureNeverCreateFolders(t *testing.T) {
	root := tempDir(t)
	source := filepath.Join(root, "template")
	if err := os.Mkdir(source, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(source)
	for _, tc := range []struct {
		name, input string
		output      interface{ Write([]byte) (int, error) }
	}{
		{"cancel", ":cancel\n", &bytes.Buffer{}},
		{"preview output closed", "\n", failingOutput{text: "Folder to create"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &formPresenter{UI: terminal.New(strings.NewReader(tc.input), tc.output, terminal.Policy{Mode: terminal.Plain})}
			_, err := p.destination(context.Background(), source, "../billing")
			if err == nil {
				t.Fatal("expected cancellation or output failure")
			}
			if _, err := os.Stat(filepath.Join(root, "billing")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("folder created: %v", err)
			}
		})
	}
}

func TestDestinationPathRejectsSymlinkParents(t *testing.T) {
	root := tempDir(t)
	target := filepath.Join(root, "real")
	if err := os.Mkdir(target, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := destinationPath(filepath.Join(root, "template"), filepath.Join(link, "billing")); err == nil || !strings.Contains(err.Error(), "symbolic links") {
		t.Fatalf("symlink accepted: %v", err)
	}
}

func TestStudioCorrectsDestinationWithoutRepeatingEarlierAnswers(t *testing.T) {
	output := filepath.Join(tempDir(t), "billing")
	code, out, errOut := studio(t, []string{"--dry-run"}, lines("acme", "billing", "", "", "", "library", ".", output, "3"))
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, errOut, out)
	}
	if strings.Count(out, "GitHub owner [") != 1 || strings.Count(out, "New package folder path [") != 2 {
		t.Fatalf("invalid path restarted setup: %s", out)
	}
	if strings.Contains(out, "These answers cannot be used together") || !strings.Contains(out, "Preview finished") {
		t.Fatalf("path was not corrected locally: %s", out)
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preview created output: %v", err)
	}
}

func TestRichDestinationCanCorrectInvalidPath(t *testing.T) {
	source := tempDir(t)
	t.Chdir(source)
	destination := filepath.Join(filepath.Dir(source), "billing team")
	var output bytes.Buffer
	p := &formPresenter{UI: terminal.New(strings.NewReader("\r\x7f"+destination+"\r"), &output, terminal.Policy{Mode: terminal.Rich})}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	path, err := p.destination(ctx, source, ".")
	if err != nil || path != destination {
		t.Fatalf("rich path %q: %v", path, err)
	}
	if !strings.Contains(output.String(), "Folder to create") {
		t.Fatalf("missing destination preview: %s", &output)
	}
	if _, err := os.Stat(destination); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("prompt created output: %v", err)
	}
}
