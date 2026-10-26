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
	appBin, setupBin := filepath.Join(host, binName), filepath.Join(t.TempDir(), binName)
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
	// Installation evidence concerns binding and resource ownership. It does not
	// call the package's example operation or assume any model/table exists.
	write(t, host, "main.go", fmt.Sprintf(`package main
import (
 "fmt"
 "os"
 "example.test/packagehost/bootstrap"
)
func main(){
 app:=bootstrap.Boot();defer app.Shutdown()
 if len(os.Args)>1 && os.Args[1]=="artisan" {
  if err:=app.MakeArtisan().Run(os.Args,false);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
  return
 }
 if %t {
  instance,err:=app.Make(%q)
  if err!=nil || instance==nil {fmt.Fprintln(os.Stderr,"missing package binding",err);os.Exit(1)}
  fmt.Println("BINDING:registered")
 }
 marker:="bundled"
 if instance,err:=app.Make(%q);err==nil {
  if custom,ok:=instance.(interface{PackageMarker()string});ok {marker=custom.PackageMarker()}
 }
 fmt.Println("PROVIDER:"+marker)
 fmt.Println("CONFIG:"+app.MakeConfig().GetString(%q+".acceptance_marker"))
}
`, metadata.WithExample, metadata.Binding, metadata.Module+".acceptance", metadata.Name))
	write(t, host, "bootstrap/app.go", `package bootstrap
import (
 "github.com/goravel/framework/foundation"
 contract "github.com/goravel/framework/contracts/foundation"
 "example.test/packagehost/config"
)
func Boot()contract.Application{return foundation.Setup().WithConfig(config.Boot).WithProviders(Providers).Create()}
`)
	write(t, host, "bootstrap/providers.go", `package bootstrap
import "github.com/goravel/framework/contracts/foundation"
func Providers()[]foundation.ServiceProvider{return []foundation.ServiceProvider{}}
`)
	write(t, host, "config/app.go", `package config
import "github.com/goravel/framework/facades"
func Boot(){}
func init(){facades.Config().Add("app",map[string]any{"name":"Package acceptance host","timezone":"UTC","locale":"en","fallback_locale":"en"})}
`)
	run(t, host, true, setupBin, "install", "--main-path=example.test/packagehost")
	before := read(t, host, "bootstrap/providers.go")
	run(t, host, true, setupBin, "install", "--main-path=example.test/packagehost")
	if read(t, host, "bootstrap/providers.go") != before {
		t.Fatal("repeated install changed registration")
	}
	run(t, host, true, "go", "mod", "tidy")
	run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
	assertOutput(t, run(t, host, true, appBin), "PROVIDER:bundled")
	assertOutput(t, run(t, host, true, appBin, "artisan", "list"), metadata.Name+":publish")
	// A deployed binary must boot without a source checkout or go.mod.
	assertOutput(t, run(t, temporaryDirectory(t), true, appBin), "PROVIDER:bundled")
	configFile := "config/" + metadata.Name + ".go"
	customConfig := fmt.Sprintf("package config\nimport \"github.com/goravel/framework/facades\"\nfunc init(){facades.Config().Add(%q,map[string]any{\"acceptance_marker\":\"host-owned-config\"})}\n", metadata.Name)
	if metadata.PublishConfig {
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "config")
		write(t, host, configFile, customConfig)
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "config")
		if read(t, host, configFile) != customConfig {
			t.Fatal("publication overwrote customized config")
		}
		run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
		assertOutput(t, run(t, host, true, appBin), "CONFIG:host-owned-config")
	} else {
		assertOutput(t, run(t, host, false, appBin, "artisan", metadata.Name+":publish", "--tag", "config"), "not enabled")
	}
	if metadata.PublishStubs && len(metadata.Stubs) > 0 {
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "stubs")
		for _, name := range metadata.Stubs {
			target := "stubs/" + metadata.Name + "/" + name
			original := read(t, root, "resources/stubs/"+name)
			if read(t, host, target) != original {
				t.Fatalf("published resource %s differs", name)
			}
			write(t, host, target, "host-owned-resource-marker")
		}
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "stubs")
		for _, name := range metadata.Stubs {
			if read(t, host, "stubs/"+metadata.Name+"/"+name) != "host-owned-resource-marker" {
				t.Fatalf("publication overwrote %s", name)
			}
		}
		run(t, host, true, appBin, "artisan", metadata.Name+":publish", "--tag", "stubs", "--force")
		for _, name := range metadata.Stubs {
			if read(t, host, "stubs/"+metadata.Name+"/"+name) != read(t, root, "resources/stubs/"+name) {
				t.Fatalf("forced publication did not restore %s", name)
			}
		}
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
type %s struct{extension.ServiceProvider}
func(p *%s)Register(app foundation.Application){
 p.ServiceProvider.Register(app)
 app.Singleton(%q,func(foundation.Application)(any,error){return &applicationMarker{},nil})
}
type applicationMarker struct{}
func(*applicationMarker)PackageMarker()string{return "host-owned-provider"}
`, metadata.Module, metadata.Provider, metadata.Provider, metadata.Module+".acceptance"))
		run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
		assertOutput(t, run(t, host, true, appBin), "PROVIDER:host-owned-provider")
		if err := os.Remove(filepath.Join(host, providerFile)); err != nil {
			t.Fatal(err)
		}
		run(t, host, true, setupBin, "install", "--main-path=example.test/packagehost")
		run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
		assertOutput(t, run(t, host, true, appBin), "PROVIDER:bundled")
	} else {
		assertOutput(t, run(t, host, false, appBin, "artisan", metadata.Name+":publish", "--tag", "provider"), "not enabled")
	}
	assertOutput(t, run(t, host, false, appBin, "artisan", metadata.Name+":publish", "--tag", "unrecognized"), "unknown resource tag")
	run(t, host, true, setupBin, "uninstall", "--main-path=example.test/packagehost")
	if metadata.PublishConfig && read(t, host, configFile) != customConfig {
		t.Fatal("uninstall removed customized config")
	}
	if metadata.PublishStubs && len(metadata.Stubs) > 0 {
		for _, name := range metadata.Stubs {
			if _, err := os.Stat(filepath.Join(host, "stubs", metadata.Name, filepath.FromSlash(name))); err != nil {
				t.Fatal("uninstall removed published resource", err)
			}
		}
	}
	if metadata.Delivery == "application-owned" {
		if _, err := os.Stat(filepath.Join(host, "modules", metadata.Name, "go.mod")); err != nil {
			t.Fatal("uninstall removed application-owned source", err)
		}
	}
	run(t, host, true, "go", "build", "-buildvcs=false", "-o", appBin, ".")
	if strings.Contains(run(t, host, true, appBin, "artisan", "list"), metadata.Name+":publish") {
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
	cmd.Env = append(os.Environ(), "APP_KEY=01234567890123456789012345678901", "APP_ENV=testing", "APP_DEBUG=false", "GOWORK=off")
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
