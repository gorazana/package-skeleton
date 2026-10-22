package unit_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/mod/modfile"

	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// This check is retained in generated packages. Both the selected module graph
// and the package/setup import closures must keep the workbench and its tools
// outside the consumer boundary. Framework-owned tools are a separate concern:
// Goravel itself requires some, so a blanket ban on all tool-shaped names would
// incorrectly reject the framework's native installation and publication code.
func TestDistributionExcludesDevelopmentModules(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate package source")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(current), "../.."))
	content, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := modfile.Parse("go.mod", content, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Tool) != 0 {
		t.Fatal("keep Go tool directives in workbench/tools/go.mod, outside the distributed package module")
	}

	development := []string{
		metadata.Module + "/workbench",
		"github.com/air-verse/air",
		"github.com/gohugoio/hugo",
		"github.com/bep/godartsass/v2",
		"github.com/bep/golibsass",
	}
	check := func(surface, output string) {
		t.Helper()
		for _, candidate := range strings.Fields(output) {
			for _, prefix := range development {
				if candidate == prefix || strings.HasPrefix(candidate, prefix+"/") {
					t.Errorf("development dependency %s entered the %s", candidate, surface)
				}
			}
		}
	}
	for _, requirement := range manifest.Require {
		check("package requirements", requirement.Mod.Path)
	}
	if t.Failed() {
		return
	}
	check("selected module graph", distributionGo(t, root, "list", "-mod=readonly", "-m", "-f={{.Path}}", "all"))
	check("package and installer import closures", distributionGo(t, root, "list", "-mod=readonly", "-deps", "-f={{.ImportPath}}", ".", "./setup"))
}

func distributionGo(t *testing.T, directory string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goBin += ".exe"
	}
	cmd := exec.CommandContext(ctx, goBin, args...)
	cmd.Dir = directory
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return string(output)
}
