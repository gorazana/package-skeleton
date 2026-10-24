package scaffold

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func generatedFiles(t *testing.T) []file {
	t.Helper()
	source := fixture(t)
	root, err := os.OpenRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	config, err := readManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	files, err := collect(root, config, Result{Module: "example.com/acme/parcel", Package: "parcel", Provider: "ParcelServiceProvider"})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// A new package is staged, then published into a freshly created directory.
// A failure at any step leaves neither a partial package nor a staging folder.
func TestNewPackageIsAllOrNothingAtEveryStep(t *testing.T) {
	files := generatedFiles(t)
	steps := []string{}
	if err := publishWithFaults(filepath.Join(tempDir(t), "pkg"), files, func(step string) error { steps = append(steps, step); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(steps) < len(files)+2 || steps[len(files)] != "create output" {
		t.Fatalf("unexpected steps: %v", steps)
	}
	for _, failing := range steps {
		t.Run(failing, func(t *testing.T) {
			parent := tempDir(t)
			output := filepath.Join(parent, "pkg")
			err := publishWithFaults(output, files, func(step string) error {
				if step == failing {
					return errors.New("injected I/O failure")
				}
				return nil
			})
			if err == nil || !strings.Contains(err.Error(), "injected I/O failure") {
				t.Fatalf("got %v", err)
			}
			entries, readErr := os.ReadDir(parent)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if len(entries) != 0 {
				t.Fatalf("partial output or staging folder left behind: %v", entries)
			}
		})
	}
}

func TestPublishRefusesADestinationCreatedAfterValidation(t *testing.T) {
	files := generatedFiles(t)
	parent := tempDir(t)
	output := filepath.Join(parent, "pkg")
	err := publishWithFaults(output, files, func(step string) error {
		if step == "create output" {
			// Another process claims the folder between validation and creation.
			write(t, filepath.Join(output, "theirs.txt"), "keep")
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "existing destinations are refused") {
		t.Fatalf("got %v", err)
	}
	if read(t, filepath.Join(output, "theirs.txt")) != "keep" {
		t.Fatal("another process's folder was modified or removed")
	}
}
