package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goravel/framework/support"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

// The compiled binary is exercised by internal/installation and tests/e2e.
// These in-process tests pin argument policy and the install/uninstall wiring.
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
