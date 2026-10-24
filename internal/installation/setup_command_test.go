package installation_test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

func TestNativeSetupCommand(t *testing.T) {
	_, currentFile, _, _ := runtime.Caller(0)
	repository := filepath.Dir(filepath.Dir(filepath.Dir(currentFile)))
	binary := filepath.Join(t.TempDir(), "package-setup")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-mod=readonly", "-o", binary, "./setup")
	build.Dir = repository
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build native setup: %v\n%s", err, output)
	}
	t.Run("errors remain nonzero", func(t *testing.T) {
		root := t.TempDir()
		for _, tc := range []struct {
			args    []string
			message string
		}{
			{[]string{"install", "--force", "--main-path=" + hostModule}, "--force"},
			{[]string{"install", "--main-path=" + hostModule}, "go.mod"},
			{[]string{"unknown"}, "install or uninstall"},
		} {
			cmd := exec.Command(binary, tc.args...)
			cmd.Dir = root
			output, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(output), tc.message) {
				t.Fatalf("setup %v: got error %v, output %q; want nonzero error containing %q", tc.args, err, output, tc.message)
			}
		}
	})
	t.Run("native install and uninstall", func(t *testing.T) {
		_, root := fixture(t, "modern")
		if metadata.Delivery == "application-owned" {
			write(t, filepath.Join(root, "go.mod"), "module "+hostModule+"\n\ngo 1.25.0\nrequire "+metadata.Module+" "+localPackageVersion()+"\nreplace "+metadata.Module+" => "+strconv.Quote(filepath.ToSlash(repository))+"\n")
		}
		for _, action := range []string{"install", "install", "uninstall"} {
			cmd := exec.Command(binary, action, "--main-path="+hostModule)
			cmd.Dir = root
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("setup %s: %v\n%s", action, err, output)
			}
			want := 1
			if action == "uninstall" {
				want = 0
			}
			assertCount(t, filepath.Join(root, "bootstrap", "providers.go"), metadata.Module, "ServiceProvider", want)
		}
	})
}
