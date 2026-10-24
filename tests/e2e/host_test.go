//go:build integration

package integration

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/mod/module"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

func TestNativeGoravelInstallationPublishingAndApplicationOverrides(t *testing.T) {
	_, current, _, _ := runtime.Caller(0)
	root, err := filepath.Abs(filepath.Join(filepath.Dir(current), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	host := temporaryDirectory(t)
	binName := "application"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	// The temporary host has no VCS history; disable stamping for its builds.
	appBin := filepath.Join(host, binName)
	setupBin := filepath.Join(t.TempDir(), binName)
	run(t, root, true, "go", "build", "-o", setupBin, "./setup")
	_, major, ok := module.SplitPathVersion(metadata.Module)
	if !ok {
		t.Fatalf("invalid module path %q", metadata.Module)
	}
	version := "v0.0.0"
	if major != "" {
		version = strings.TrimPrefix(major, "/") + ".0.0"
	}
	write(t, host, "go.mod", fmt.Sprintf("module example.test/packagehost\n\ngo 1.25.0\n\nrequire (\n github.com/goravel/framework v1.18.0\n %s %s\n)\n\nreplace %s => %s\n", metadata.Module, version, metadata.Module, strconv.Quote(filepath.ToSlash(root))))
	write(t, host, "main.go", fmt.Sprintf(`package main
import (
 "fmt"
 "os"
 "example.test/packagehost/bootstrap"
 extension %q
)
func main() {
 app := bootstrap.Boot()
 defer app.Shutdown()
 if len(os.Args)>1 && os.Args[1]=="artisan" {
  if err:=app.MakeArtisan().Run(os.Args,false);err!=nil {fmt.Fprintln(os.Stderr,err);os.Exit(1)}
  return
 }
 service,err:=extension.Resolve(app)
 if err!=nil {fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 value,err:=service.Greet("Ada")
 if err!=nil {fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 fmt.Println("RESULT:"+value)
}
`, metadata.Module))
	write(t, host, "bootstrap/app.go", `package bootstrap
import (
 "github.com/goravel/framework/foundation"
 contract "github.com/goravel/framework/contracts/foundation"
 "example.test/packagehost/config"
)
func Boot() contract.Application {
 return foundation.Setup().WithConfig(config.Boot).WithProviders(Providers).Create()
}
`)
	write(t, host, "bootstrap/providers.go", `package bootstrap
import "github.com/goravel/framework/contracts/foundation"
func Providers() []foundation.ServiceProvider { return []foundation.ServiceProvider{} }
`)
	write(t, host, "config/app.go", `package config
import "github.com/goravel/framework/facades"
func Boot() {}
func init(){facades.Config().Add("app",map[string]any{"name":"Package acceptance host","timezone":"UTC","locale":"en","fallback_locale":"en"})}
`)
	// Direct execution exercises the same setup entry point native package:install
	// invokes, without asking Go to fetch this not-yet-released local module.
	run(t, host, true, setupBin, "install", "--main-path=example.test/packagehost")
	before := read(t, host, "bootstrap/providers.go")
	run(t, host, true, setupBin, "install", "--main-path=example.test/packagehost")
	if got := read(t, host, "bootstrap/providers.go"); got != before {
		t.Fatal("repeated install changed registration")
	}
	run(t, host, true, "go", "mod", "tidy")
	run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
	assertOutput(t, run(t, host, true, appBin), "RESULT:Hello, Ada!")
	if metadata.WithCommands {
		assertOutput(t, run(t, host, true, appBin, "artisan", metadata.Name+":greet", "Grace"), "Hello, Grace!")
	} else if strings.Contains(run(t, host, true, appBin, "artisan", "list"), metadata.Name+":greet") {
		t.Fatal("disabled business command is registered")
	}

	// Production binaries must not require source or go.mod just to boot.
	noSource := temporaryDirectory(t)
	assertOutput(t, run(t, noSource, true, appBin), "RESULT:Hello, Ada!")

	greeting := "Hello"
	configFile := "config/" + metadata.Name + ".go"
	customConfig := fmt.Sprintf("package config\nimport \"github.com/goravel/framework/facades\"\nfunc init(){facades.Config().Add(%q,map[string]any{\"greeting\":\"Bonjour\"})}\n", metadata.Name)
	if metadata.PublishConfig {
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "config")
		write(t, host, configFile, customConfig)
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "config")
		if metadata.PublishConfig && read(t, host, configFile) != customConfig {
			t.Fatal("publication overwrote customized config without force")
		}
		run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
		greeting = "Bonjour"
		assertOutput(t, run(t, host, true, appBin), "RESULT:"+greeting+", Ada!")
	} else {
		assertOutput(t, run(t, host, false, appBin, "artisan", metadata.Name+":publish", "--tag", "config"), "not enabled")
	}
	stubFile := "stubs/" + metadata.Name + "/greeting.stub"
	if metadata.PublishStubs {
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "stubs")
		write(t, host, stubFile, "Application {{.Name}}")
		assertOutput(t, run(t, host, true, appBin), "RESULT:Application Ada")
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "stubs")
		if read(t, host, stubFile) != "Application {{.Name}}" {
			t.Fatal("publication overwrote customized stub")
		}
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "stubs", "--force")
		assertOutput(t, run(t, host, true, appBin), "RESULT:"+greeting+", Ada!")
	} else {
		assertOutput(t, run(t, host, false, appBin, "artisan", metadata.Name+":publish", "--tag", "stubs"), "not enabled")
	}
	if metadata.PublishProvider {
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "provider")
		providerFile := "app/providers/" + metadata.Name + "_service_provider.go"
		write(t, host, providerFile, fmt.Sprintf(`package providers
import (
 "github.com/goravel/framework/contracts/foundation"
 extension %q
)
type %s struct { extension.ServiceProvider }
func (p *%s) Register(app foundation.Application) {
 app.Singleton(extension.Binding,func(_ foundation.Application)(any,error){return &applicationService{},nil})
}
type applicationService struct{}
func (*applicationService) Greet(name string)(string,error){return "Custom provider "+name,nil}
`, metadata.Module, metadata.Provider, metadata.Provider))
		run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
		assertOutput(t, run(t, host, true, appBin), "RESULT:Custom provider Ada")
		if err := os.Remove(filepath.Join(host, providerFile)); err != nil {
			t.Fatal(err)
		}
		run(t, host, true, setupBin, "install", "--main-path=example.test/packagehost")
		run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
		assertOutput(t, run(t, host, true, appBin), "RESULT:"+greeting+", Ada!")
	} else {
		assertOutput(t, run(t, host, false, appBin, "artisan", metadata.Name+":publish", "--tag", "provider"), "not enabled")
	}
	bad := run(t, host, false, appBin, "artisan", metadata.Name+":publish", "--tag", "unrecognized")
	assertOutput(t, bad, "unknown resource tag")

	run(t, host, true, setupBin, "uninstall", "--main-path=example.test/packagehost")
	if metadata.PublishConfig && read(t, host, configFile) != customConfig {
		t.Fatal("uninstall removed customized config")
	}
	if metadata.PublishStubs {
		if _, err := os.Stat(filepath.Join(host, stubFile)); err != nil {
			t.Fatal("uninstall removed published stub", err)
		}
	}
	if metadata.Delivery == "application-owned" {
		owned := filepath.Join(host, "modules", metadata.Name, "go.mod")
		if _, err := os.Stat(owned); err != nil {
			t.Fatal("uninstall removed application-owned source", err)
		}
	}
	run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
	if output := run(t, host, true, appBin, "artisan", "list"); strings.Contains(output, metadata.Name+":greet") {
		t.Fatal("uninstall left package command registered")
	}
}

func temporaryDirectory(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// integrationCoverage returns the directory for process coverage when the
// coverage runner requests consumer evidence. Binaries built by this test then
// record which package statements the real setup command and consuming
// application executed; scripts/coverage/run.sh converts and merges them.
func integrationCoverage() string { return os.Getenv("GORAZANA_INTEGRATION_COVERDIR") }

func run(t *testing.T, dir string, success bool, executable string, args ...string) string {
	t.Helper()
	coverage := integrationCoverage()
	if coverage != "" && executable == "go" && len(args) > 0 && args[0] == "build" {
		// Go emits process coverage only when the main package is instrumented
		// too; the runner later keeps only this module's statements.
		args = append([]string{"build", "-cover", "-covermode=atomic", "-coverpkg=./...," + metadata.Module + "/..."}, args[1:]...)
	}
	cmd := exec.Command(executable, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "APP_KEY=01234567890123456789012345678901", "APP_ENV=testing", "APP_DEBUG=false", "GOWORK=off", "GOTOOLCHAIN=local")
	if coverage != "" {
		cmd.Env = append(cmd.Env, "GOCOVERDIR="+coverage)
	}
	out, err := cmd.CombinedOutput()
	if success && err != nil {
		t.Fatalf("%s %v failed: %v\n%s", executable, args, err, out)
	}
	if !success && err == nil {
		t.Fatalf("%s %v unexpectedly succeeded:\n%s", executable, args, out)
	}
	return string(out)
}
func write(t *testing.T, root, name, content string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
func read(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func assertOutput(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Fatalf("output does not contain %q:\n%s", want, got)
	}
}
