package generation_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/elcomware/goravel-package-skeleton/internal/scaffold"
)

// Goravel identifies providers by their displayed Go type. Two generated
// packages must remain distinct when installed into the same application.
func TestGeneratedPackagesCoexistInNativeProviderRepository(t *testing.T) {
	if testing.Short() {
		t.Skip("generated package composition; run without -short")
	}
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the template repository")
	}
	source, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(current), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"parcel", "parcel_", "app_"} {
		if _, err := scaffold.Generate(source, scaffold.Options{
			Module: "example.com/composition/" + name, Package: name,
			Output: filepath.Join(parent, name),
		}); err != nil {
			t.Fatal(err)
		}
	}
	host := filepath.Join(parent, "host")
	providerDirectory := filepath.Join(host, "app", "providers")
	if err := os.MkdirAll(providerDirectory, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"parcel", "parcel_", "app_"} {
		// Compile the actual published sources together, as a consuming app
		// does. Their exported names share one providers package namespace.
		contents := read(t, filepath.Join(parent, name), "resources/publish/provider.go.stub")
		if err := os.WriteFile(filepath.Join(providerDirectory, name+"_service_provider.go"), []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	module := fmt.Sprintf(`module example.com/composition/host

go 1.25.0

require (
    example.com/composition/parcel v0.0.0
    example.com/composition/parcel_ v0.0.0
    example.com/composition/app_ v0.0.0
    github.com/goravel/framework v1.18.0
)

replace example.com/composition/parcel => %s
replace example.com/composition/parcel_ => %s
replace example.com/composition/app_ => %s
`, strconv.Quote(filepath.ToSlash(filepath.Join(parent, "parcel"))), strconv.Quote(filepath.ToSlash(filepath.Join(parent, "parcel_"))), strconv.Quote(filepath.ToSlash(filepath.Join(parent, "app_"))))
	test := `package host_test

import (
    "testing"
    "github.com/goravel/framework/contracts/foundation"
    native "github.com/goravel/framework/foundation"
    parcel "example.com/composition/parcel"
    parcelunderscore "example.com/composition/parcel_"
    appunderscore "example.com/composition/app_"
    hostproviders "example.com/composition/host/app/providers"
)

func TestAllProvidersAreRetained(t *testing.T) {
    cases := map[string][]foundation.ServiceProvider{
        "package providers": {&parcel.ServiceProvider{}, &parcelunderscore.ServiceProvider{}, &appunderscore.ServiceProvider{}, &hostproviders.AppServiceProvider{}},
        "published providers": {&hostproviders.ParcelServiceProvider{}, &hostproviders.Parcel_ServiceProvider{}, &hostproviders.App_ServiceProvider{}, &hostproviders.AppServiceProvider{}},
    }
    for name, providers := range cases {
        t.Run(name, func(t *testing.T) {
            repository := native.NewProviderRepository()
            repository.Add(providers)
            if count := len(repository.LoadFromConfig(nil)); count != len(providers) {
                t.Fatalf("native provider repository retained %d providers, want %d", count, len(providers))
            }
        })
    }
    if parcel.Binding == parcelunderscore.Binding || parcel.Binding == appunderscore.Binding || parcelunderscore.Binding == appunderscore.Binding {
        t.Fatal("generated packages share a container binding")
    }
}
`
	hostProvider := `package providers

import "github.com/goravel/framework/contracts/foundation"

type AppServiceProvider struct{}
func (*AppServiceProvider) Register(foundation.Application) {}
func (*AppServiceProvider) Boot(foundation.Application) {}
`
	for name, contents := range map[string]string{"go.mod": module, "composition_test.go": test, "app/providers/app_service_provider.go": hostProvider} {
		if err := os.WriteFile(filepath.Join(host, name), []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	goCommand(t, host, "mod", "tidy")
	goCommand(t, host, "test", "-mod=readonly", "-count=1", "./...")
	// This accepted identifier previously silently removed the workbench's
	// AppServiceProvider and made native application bootstrap panic.
	goCommand(t, filepath.Join(parent, "app_", "workbench"), "test", "-mod=readonly", "-count=1", "-run=^TestWorkbench$/^application_service$", ".")
}
