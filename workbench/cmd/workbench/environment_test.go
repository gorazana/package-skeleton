package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareKeyNormalisesOnlyEmptyKeys(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		hasKey            bool
	}{
		{"existing key is untouched", "APP_NAME=x\nAPP_KEY=base64:abc\n", "APP_NAME=x\nAPP_KEY=base64:abc\n", true},
		{"exported key is recognised", "export APP_KEY=abc\n", "export APP_KEY=abc\n", true},
		{"colon separator", "APP_KEY: abc\n", "APP_KEY: abc\n", true},
		{"missing key is appended", "APP_NAME=x\n", "APP_NAME=x\nAPP_KEY=\n", false},
		{"missing key after a final line without newline", "APP_NAME=x", "APP_NAME=x\nAPP_KEY=\n", false},
		{"windows line endings are kept", "A=1\r\nB=2", "A=1\r\nB=2\r\nAPP_KEY=\r\n", false},
		{"empty double quotes", "APP_KEY=\"\"\n", "APP_KEY=\n", false},
		{"empty single quotes keep their comment", "APP_KEY='' # set by setup\n", "APP_KEY= # set by setup\n", false},
		{"comment-only value", "APP_KEY=#todo\r\n", "APP_KEY= #todo\r\n", false},
		{"indented key keeps its indentation", "  APP_KEY=\n", "  APP_KEY=\n", false},
		{"byte order mark is preserved", "\ufeffAPP_NAME=x\n", "\ufeffAPP_NAME=x\nAPP_KEY=\n", false},
		{"empty file", "", "APP_KEY=\n", false},
		// Goravel replaces the first literal APP_KEY= in the file, so the active
		// empty key is moved ahead of commented text containing it.
		{"key moved ahead of commented text", "# APP_KEY=old\nAPP_KEY=", "APP_KEY=\n# APP_KEY=old\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, hasKey, err := prepareKey(tc.input)
			if err != nil || got != tc.want || hasKey != tc.hasKey {
				t.Fatalf("prepareKey(%q) = %q, %v, %v; want %q, %v", tc.input, got, hasKey, err, tc.want, tc.hasKey)
			}
		})
	}
	if _, _, err := prepareKey("APP_KEY=a\nAPP_KEY=b\n"); err == nil || !strings.Contains(err.Error(), "multiple APP_KEY entries") {
		t.Fatalf("duplicate keys: %v", err)
	}
}

func TestWorkspaceMustBeARealDirectory(t *testing.T) {
	parent := t.TempDir()
	real := filepath.Join(parent, "real")
	for _, name := range []string{filepath.Join(parent, "go.mod"), filepath.Join(real, "go.mod")} {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("module x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := validateWorkspace(real); err != nil {
		t.Fatalf("real workbench: %v", err)
	}
	link := filepath.Join(parent, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	if err := validateWorkspace(link); err == nil || !strings.Contains(err.Error(), "not a symlink") {
		t.Fatalf("symlinked workbench: %v", err)
	}
}

func TestMainShowsHelpWithoutPreparingAnything(t *testing.T) {
	previous := os.Args
	os.Args = []string{"workbench", "help"}
	t.Cleanup(func() { os.Args = previous })
	t.Chdir(t.TempDir())
	if code := mainExit(); code != 0 {
		t.Fatalf("help exit code %d", code)
	}
	if entries, _ := os.ReadDir("."); len(entries) != 0 {
		t.Fatalf("help prepared files: %v", entries)
	}
	os.Args = []string{"workbench", "unknown"}
	if code := mainExit(); code != 2 {
		t.Fatalf("invalid command exit code %d", code)
	}
}
