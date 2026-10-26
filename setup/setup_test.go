package main

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/goravel/framework/support"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

// In-process checks pin argument policy and installation wiring. The compiled
// CLI checks below also assert exit statuses and package-qualified diagnostics.
func TestArgumentsRequireExactlyOneActionAndRejectForce(t *testing.T) {
	for _, args := range [][]string{nil, {"--main-path=x"}, {"install", "uninstall"}, {"install", "install"}} {
		if err := validateArguments(args); err == nil || !strings.Contains(err.Error(), "exactly one action") {
			t.Errorf("%v: %v", args, err)
		}
	}
	for _, force := range []string{"--force", "-f", "--force=true"} {
		if err := validateArguments([]string{"install", force}); err == nil || !strings.Contains(err.Error(), "--force is not supported") {
			t.Errorf("%s: %v", force, err)
		}
	}
	for _, action := range []string{"install", "uninstall"} {
		if err := validateArguments([]string{action, "--main-path=example.com/host"}); err != nil {
			t.Errorf("%s: %v", action, err)
		}
	}
	if err := run([]string{"setup", "install", "--force"}); err == nil {
		t.Fatal("run accepted --force")
	}
}

func TestRunInstallsAndUninstallsTheProviderRegistration(t *testing.T) {
	if metadata.Delivery == "application-owned" {
		t.Skip("application-owned installation is exercised against a real module by tests/e2e")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	previous := support.RelativePath
	support.RelativePath = root
	t.Cleanup(func() { support.RelativePath = previous })
	writeSetupHost(t, root)
	providers := filepath.Join(root, "bootstrap", "providers.go")
	for _, step := range []struct {
		action     string
		registered bool
	}{{"install", true}, {"install", true}, {"uninstall", false}} {
		if err := run([]string{"setup", step.action, "--main-path=example.com/host"}); err != nil {
			t.Fatalf("%s: %v", step.action, err)
		}
		data, err := os.ReadFile(providers)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(data), "&"+metadata.Name+".ServiceProvider{}"); got != map[bool]int{true: 1, false: 0}[step.registered] {
			t.Fatalf("after %s: %d registrations\n%s", step.action, got, data)
		}
	}
}

func TestRunRejectsMigrationPathsOutsideTheHost(t *testing.T) {
	if len(metadata.Migrations) == 0 {
		t.Skip("package has no declared migrations")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	previousRoot, previousPaths := support.RelativePath, support.Config.Paths
	support.RelativePath = root
	t.Cleanup(func() { support.RelativePath, support.Config.Paths = previousRoot, previousPaths })
	err = run([]string{"setup", "install", "--main-path=example.com/host", `--paths={"Migrations":"../outside"}`})
	if err == nil || !strings.Contains(err.Error(), "path must remain inside application") {
		t.Fatalf("unsafe host path accepted: %v", err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("host resolution wrote files before failing: %v, %v", entries, err)
	}
}

func TestCompiledSetupExitStatusAndDiagnostics(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "setup")
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	goBinary := filepath.Join(runtime.GOROOT(), "bin", "go")
	buildArgs := []string{"build", "-mod=readonly", "-o", executable}
	coverageDirectory := ""
	if directory := flag.Lookup("test.gocoverdir"); directory != nil && directory.Value.String() != "" {
		coverageDirectory = directory.Value.String()
		// Go test merges only binaries with matching coverage metadata. Match
		// the parent's selected packages, including when -coverpkg=./... is used.
		metadataDirectory := t.TempDir()
		parentBinary, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		probe := exec.CommandContext(ctx, parentBinary, "-test.run=^$", "-test.gocoverdir="+metadataDirectory)
		if output, err := probe.CombinedOutput(); err != nil {
			t.Fatalf("inspect parent coverage metadata: %v\n%s", err, output)
		}
		list := exec.CommandContext(ctx, goBinary, "tool", "covdata", "pkglist", "-i="+metadataDirectory)
		packages, err := list.CombinedOutput()
		if err != nil {
			t.Fatalf("read parent coverage packages: %v\n%s", err, packages)
		}
		buildArgs = append(buildArgs, "-cover", "-covermode="+testing.CoverMode(), "-coverpkg="+strings.Join(strings.Fields(string(packages)), ","))
	}
	buildArgs = append(buildArgs, ".")
	build := exec.CommandContext(ctx, goBinary, buildArgs...)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("compile setup: %v\n%s", err, output)
	}
	type setupCase struct {
		name    string
		args    []string
		message string
		code    int
	}
	tests := []setupCase{
		{"missing action", nil, metadata.Name + " setup: specify exactly one action", 1},
		{"force refused", []string{"install", "--force", "--main-path=example.com/host"}, metadata.Name + " setup: --force is not supported", 1},
		{"host checkout missing", []string{"install", "--main-path=example.com/host"}, "go.mod", 1},
	}
	if len(metadata.Migrations) > 0 {
		tests = append(tests, setupCase{
			"host path escapes", []string{"install", "--main-path=example.com/host", `--paths={"Migrations":"../outside"}`}, metadata.Name + " setup: path must remain inside application", 1,
		})
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := exec.CommandContext(ctx, executable, test.args...)
			command.Dir = t.TempDir()
			command.Env = os.Environ()
			if coverageDirectory != "" {
				command.Env = append(command.Env, "GOCOVERDIR="+coverageDirectory)
			}
			output, err := command.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != test.code || !strings.Contains(string(output), test.message) {
				t.Fatalf("setup %v: exit %v, output %q; want status %d containing %q", test.args, err, output, test.code, test.message)
			}
		})
	}
	if metadata.Delivery != "application-owned" {
		t.Run("successful installation lifecycle", func(t *testing.T) {
			root := t.TempDir()
			writeSetupHost(t, root)
			for _, action := range []string{"install", "install", "uninstall"} {
				command := exec.CommandContext(ctx, executable, action, "--main-path=example.com/host")
				command.Dir = root
				command.Env = os.Environ()
				if coverageDirectory != "" {
					command.Env = append(command.Env, "GOCOVERDIR="+coverageDirectory)
				}
				if output, err := command.CombinedOutput(); err != nil {
					t.Fatalf("setup %s must exit successfully: %v\n%s", action, err, output)
				}
				providers, err := os.ReadFile(filepath.Join(root, "bootstrap", "providers.go"))
				if err != nil {
					t.Fatal(err)
				}
				want := 1
				if action == "uninstall" {
					want = 0
				}
				if count := strings.Count(string(providers), "&"+metadata.Name+".ServiceProvider{}"); count != want {
					t.Fatalf("after compiled %s: got %d registrations, want %d\n%s", action, count, want, providers)
				}
			}
		})
	}
}

func writeSetupHost(t *testing.T, root string) {
	t.Helper()
	files := map[string]string{
		"go.mod": "module example.com/host\n\ngo 1.25.0\n",
		"bootstrap/app.go": `package bootstrap
import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/foundation"
)
func Boot() contractsfoundation.Application {
	return foundation.Setup().WithProviders(Providers).Start()
}
`,
		"bootstrap/providers.go": "package bootstrap\nimport \"github.com/goravel/framework/contracts/foundation\"\nfunc Providers() []foundation.ServiceProvider { return []foundation.ServiceProvider{} }\n",
	}
	for name, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
