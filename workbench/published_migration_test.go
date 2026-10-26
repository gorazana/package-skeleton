package main_test

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPublishedMigrationOverridesBundledExample(t *testing.T) {
	source, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// Publishing rejects symlink ancestors. Resolve platform temp aliases such
	// as macOS /var before using the directory as a real application root.
	host, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	copyWorkbenchSource(t, source, host)
	environment := environmentWith(map[string]string{
		"WORKBENCH_TEST_SCENARIO": "published_migration",
		"WORKBENCH_MIGRATIONS":    "true",
		"APP_ENV":                 "testing",
		"APP_KEY":                 "12345678901234567890123456789012",
		"APP_DEBUG":               "false",
		"DB_DATABASE":             filepath.Join(host, "published.sqlite"),
		"LOG_PATH":                filepath.Join(host, "workbench.log"),
		"SKELETON_GREETING":       "Hello",
	})
	run := func(arguments ...string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, "go", arguments...)
		command.Dir, command.Env = host, environment
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("go %s: %v\n%s", strings.Join(arguments, " "), err, output)
		}
	}
	// Point the copied host at the package under development instead of the
	// temporary directory's parent. All publication writes stay in this host.
	run("mod", "edit", "-replace=github.com/gorazana/package-skeleton="+filepath.Dir(source))
	run("run", ".", "artisan", "skeleton:publish", "--tag=migrations")

	migration := filepath.Join(host, "database", "migrations", "create_skeleton_records.go")
	content, err := os.ReadFile(migration)
	if err != nil {
		t.Fatalf("native publisher did not create the host migration: %v", err)
	}
	const original = `table.String("name")`
	if strings.Count(string(content), original) != 1 {
		t.Fatal("published example has no unique name column to extend in the test host")
	}
	content = []byte(strings.Replace(string(content), original, original+"\n\t\ttable.String(\"host_note\")", 1))
	if err := os.WriteFile(migration, content, 0o644); err != nil {
		t.Fatal(err)
	}
	// Rebuild after publication and customization. The new host-only column,
	// registration count, and rollback are checked through real Goravel/SQLite.
	run("test", "-count=1", "-run=^TestWorkbenchProcess$", ".")
}

func copyWorkbenchSource(t *testing.T, source, destination string) {
	t.Helper()
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if relative != "." {
				if omitWorkbenchDirectory(entry.Name()) {
					return filepath.SkipDir
				}
				// A nested module is a separate tool/application, not host source.
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir
				} else if !os.IsNotExist(err) {
					return err
				}
			}
			return nil
		}
		// Embedded templates, styles and other resources are build inputs too.
		// Only the process helper's test is retained, so this publication test
		// and other parent tests cannot recursively launch copied hosts.
		if (strings.HasSuffix(entry.Name(), "_test.go") && relative != "workbench_test.go") || omitWorkbenchFile(entry.Name()) {
			return nil
		}
		if !entry.Type().IsRegular() {
			return &fs.PathError{Op: "copy workbench source", Path: path, Err: fs.ErrInvalid}
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func omitWorkbenchDirectory(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch strings.ToLower(name) {
	case "vendor", "node_modules", "tools", "storage", "logs", "log", "build", "bin", "tmp", "temp":
		return true
	}
	return false
}

func omitWorkbenchFile(name string) bool {
	name = strings.ToLower(name)
	if strings.HasPrefix(name, ".") {
		return true
	}
	for _, extension := range []string{".db", ".sqlite", ".sqlite3", ".log"} {
		if strings.HasSuffix(name, extension) || strings.Contains(name, extension+"-") || strings.Contains(name, extension+".") {
			return true
		}
	}
	if strings.HasSuffix(name, ".pem") || strings.HasSuffix(name, ".key") {
		return true
	}
	// Keep source and ordinary assets (including local.css), but omit private
	// developer configuration in the common serialization formats.
	switch filepath.Ext(name) {
	case ".json", ".yaml", ".yml", ".toml", ".ini", ".conf", ".config", ".properties", ".xml", ".txt":
		for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '.' || r == '-' || r == '_' }) {
			switch part {
			case "local", "private", "secret", "secrets", "credential", "credentials":
				return true
			}
		}
	}
	return false
}
