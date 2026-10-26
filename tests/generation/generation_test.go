package generation_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

// Exercise the actual CLI and complete reviewed manifest. The output excludes
// this test and the generator, so testing the generated module cannot recurse.
func TestGeneratedPackagesAndNativeWorkbench(t *testing.T) {
	if testing.Short() {
		t.Skip("complete generated-package acceptance matrix; run without -short")
	}
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the template repository")
	}
	source, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(current), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, profile := range []struct {
		name, module, pkg string
		migrations        bool
		inPlace           bool
	}{
		{"defaults_in_place", "example.com/acme/parcel", "parcel", false, true},
		{"copy_major_version_and_migrations", "example.com/acme/skeleton-tools/v2", "parcel_kit", true, false},
	} {
		t.Run(profile.name, func(t *testing.T) {
			parent, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(parent, "generated package")
			metadataBefore := read(t, source, "internal/metadata/metadata.go")
			cliSource := source
			args := []string{"run", "./cmd/configure", "--module", profile.module, "--package", profile.pkg, "--description", "Generated acceptance package", "--author", "Acceptance author"}
			if profile.inPlace {
				copyTemplate(t, source, output)
				cliSource = output
				args = append(args, "--in-place")
			} else {
				args = append(args, "--output", output)
			}
			if profile.migrations {
				args = append(args, "--with-migrations")
			}
			var report scaffold.Result
			if err := json.Unmarshal([]byte(goCommand(t, cliSource, args...)), &report); err != nil {
				t.Fatalf("CLI result is not JSON: %v", err)
			}
			if report.Module != profile.module || report.Package != profile.pkg || report.WithMigrations != profile.migrations || report.InPlace != profile.inPlace || report.DryRun {
				t.Fatalf("incorrect generation report: %+v", report)
			}
			if read(t, source, "internal/metadata/metadata.go") != metadataBefore {
				t.Fatal("generation changed template metadata")
			}
			if got := read(t, output, "CHANGELOG.md"); got != "# Changelog\n\n## Unreleased\n" {
				t.Fatalf("generated package inherited release history or changed its fresh changelog: %q", got)
			}
			for _, name := range []string{
				"README.md", "LICENSE", "CHANGELOG.md", "go.mod", "go.sum", "setup/setup.go", ".gitattributes",
				"package.go", profile.pkg + "_service_provider.go", "core/services/" + profile.pkg + "_service.go", "core/providers/" + profile.pkg + "_service_provider.go",
				"config/options.go", "routes/web.go", "resources/embed.go", "resources/stubs/" + profile.pkg + ".stub",
				"core/models/" + profile.pkg + "_record.go",
				"facades/" + profile.pkg + ".go", "core/console/commands/" + profile.pkg + "_greet.go",
				"workbench/cmd/workbench/main.go", "workbench/ci/verify.sh", "workbench/Makefile",
				"workbench/.air.toml", "workbench/tools/go.mod", "workbench/tools/go.sum",
				"config/" + profile.pkg + ".go.stub", "resources/publish/provider.go.stub",
				"tests/e2e/host_test.go", ".github/workflows/ci.yml",
				".github/dependabot.yml", "workbench/go.mod", "workbench/go.sum",
				"workbench/main.go", "workbench/.env.example", "workbench/workbench_test.go",
				"workbench/app/http/controllers/" + profile.pkg + "_controller.go",
				"workbench/app/facades/" + profile.pkg + ".go",
				"workbench/app/models/" + profile.pkg + "_record.go",
				"workbench/app/services/" + profile.pkg + "_service.go",
				"workbench/app/providers/app_service_provider.go",
				"workbench/config/" + profile.pkg + ".go",
				"database/migrations/create_" + profile.pkg + "_records.go",
			} {
				read(t, output, name)
			}
			for _, name := range []string{"app", "template.json", "README.package.md", "docs/CHANGELOG.package.md", "cmd/configure", "cmd/workbench", "commands", "console", "service.go", "options.go", "internal/scaffold", "tests/generation", "docs/superpowers", "docs/RESEARCH.md", "docs/IMPLEMENTATION_STATUS.md", "docs/UPGRADING.md", "workbench/.env", "workbench/database/workbench.sqlite"} {
				if _, err := os.Lstat(filepath.Join(output, filepath.FromSlash(name))); !os.IsNotExist(err) {
					t.Errorf("authoring or runtime path was emitted: %s (%v)", name, err)
				}
			}
			for _, name := range report.Files {
				if strings.Contains(read(t, output, name), "github.com/gorazana/package-skeleton") {
					t.Errorf("original module remains in %s", name)
				}
			}
			if got := read(t, output, "README.md"); !strings.Contains(got, "Generated acceptance package") || !strings.Contains(got, "Acceptance author") {
				t.Fatal("generated README does not contain configured metadata")
			}
			if help := goCommand(t, output, "run", "-C", "workbench", "./cmd/workbench", "--help"); !strings.Contains(help, "go run -C workbench ./cmd/workbench serve") {
				t.Fatalf("generated workbench helper is unavailable: %s", help)
			}
			goCommand(t, output, "test", "-mod=readonly", "-count=1", "./...")
			goCommand(t, output, "vet", "-mod=readonly", "./...")
			goCommand(t, output, "test", "-mod=readonly", "-tags=integration", "-count=1", "./tests/e2e")
			workbench := filepath.Join(output, "workbench")
			goCommand(t, workbench, "test", "-mod=readonly", "-count=1", "./...")
			goCommand(t, workbench, "vet", "-mod=readonly", "./...")
		})
	}
}

// Copy the actual working template, including uncommitted implementation files,
// into an isolated checkout. Keep repository metadata and local runtime data out
// of this fixture so in-place acceptance cannot touch the source repository.
func copyTemplate(t *testing.T, source, destination string) {
	t.Helper()
	err := filepath.WalkDir(source, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, name)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(relative)
		if entry.IsDir() {
			if slash == ".git" || slash == "workbench/storage" || slash == "workbench/build" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(destination, relative), 0755)
		}
		if slash == "workbench/.env" || strings.HasSuffix(slash, ".sqlite") || strings.HasSuffix(slash, ".sqlite3") || strings.HasSuffix(slash, ".db") {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return &fs.PathError{Op: "copy template fixture", Path: name, Err: fs.ErrInvalid}
		}
		content, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(destination, relative), content, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

func goCommand(t *testing.T, directory string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goBin += ".exe"
	}
	cmd := exec.CommandContext(ctx, goBin, args...)
	cmd.Dir = directory
	// Disposable copies have no VCS identity. Do not let Go discover an unrelated
	// repository above the operating system's temporary directory.
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS="+strings.TrimSpace(os.Getenv("GOFLAGS")+" -buildvcs=false"), "PATH="+filepath.Dir(goBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Logf("%s: go %s", filepath.Base(directory), strings.Join(args, " "))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s failed: %v\n%s", strings.Join(args, " "), err, output)
	}
	return string(output)
}

func read(t *testing.T, root, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(content)
}
