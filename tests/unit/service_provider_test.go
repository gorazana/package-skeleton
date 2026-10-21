package unit_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/elcomware/goravel-package-skeleton/contracts"
	"github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/foundation"

	packageapi "github.com/elcomware/goravel-package-skeleton"
)

// This is a narrow provider boundary adapter, not an application integration
// harness. The workbench runs the actual framework in isolated processes.
type providerApp struct {
	foundation.Application
	configuration config.Config
	base          string
	factory       func(foundation.Application) (any, error)
	value         any
	err           error
}

func (a *providerApp) Singleton(_ any, factory func(foundation.Application) (any, error)) {
	a.factory = factory
}
func (a *providerApp) MakeConfig() config.Config { return a.configuration }
func (a *providerApp) BasePath(parts ...string) string {
	return filepath.Join(append([]string{a.base}, parts...)...)
}
func (a *providerApp) Make(_ any) (any, error) {
	if a.factory != nil {
		return a.factory(a)
	}
	return a.value, a.err
}

func TestProviderResolvesHostConfiguration(t *testing.T) {
	app := &providerApp{configuration: testConfig(t, map[string]any{"greeting": "Salut"}), base: t.TempDir()}
	(&packageapi.ServiceProvider{}).Register(app)
	svc, err := packageapi.Resolve(app)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Greet("Ada")
	if err != nil || got != "Salut, Ada!" {
		t.Fatalf("resolved service = %q, %v", got, err)
	}
}

type customService struct{}

func (*customService) Greet(name string) (string, error) { return "Custom " + name, nil }

func TestProviderAllowsApplicationFactoryReplacement(t *testing.T) {
	app := &providerApp{base: t.TempDir()}
	(&packageapi.ServiceProvider{Factory: func(_ foundation.Application, _ packageapi.Options) (contracts.Service, error) {
		return &customService{}, nil
	}}).Register(app)
	svc, err := packageapi.Resolve(app)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Greet("Ada")
	if err != nil || got != "Custom Ada" {
		t.Fatalf("replacement = %q,%v", got, err)
	}
}

func TestResolveReportsUnregisteredOrIncorrectService(t *testing.T) {
	for _, app := range []*providerApp{{err: errors.New("binding absent")}, {value: "wrong type"}, {value: nil}} {
		if _, err := packageapi.Resolve(app); err == nil {
			t.Fatal("invalid container result accepted")
		}
	}
}

func TestResolveRejectsTypedNilService(t *testing.T) {
	var missing *customService
	app := &providerApp{value: missing}
	if service, err := packageapi.Resolve(app); err == nil {
		t.Fatalf("typed nil container result accepted as a service: %T", service)
	}
}
