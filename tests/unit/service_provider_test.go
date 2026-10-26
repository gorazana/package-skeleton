package unit_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/gorazana/package-skeleton/contracts"
	"github.com/gorazana/package-skeleton/internal/testsupport"

	packageapi "github.com/gorazana/package-skeleton"
)

// This is a narrow provider boundary adapter, not an application integration
// harness. internal/testapp and the workbench boot the framework in isolated
// processes. The concrete base resolves unregistered optional facades to nil.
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
	app := &providerApp{Application: testsupport.NewApplication(), configuration: testConfig(t, map[string]any{"greeting": "Salut"}), base: t.TempDir()}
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
	app := &providerApp{Application: testsupport.NewApplication(), base: t.TempDir()}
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
	for _, app := range []*providerApp{{Application: testsupport.NewApplication(), err: errors.New("binding absent")}, {Application: testsupport.NewApplication(), value: "wrong type"}, {Application: testsupport.NewApplication(), value: nil}} {
		if _, err := packageapi.Resolve(app); err == nil {
			t.Fatal("invalid container result accepted")
		}
	}
}

func TestResolveRejectsTypedNilService(t *testing.T) {
	var missing *customService
	app := &providerApp{Application: testsupport.NewApplication(), value: missing}
	if service, err := packageapi.Resolve(app); err == nil {
		t.Fatalf("typed nil container result accepted as a service: %T", service)
	}
}

// The root type must forward every lifecycle hook to the core implementation,
// keeping the package identity while sharing behaviour.
type bootingApp struct {
	providerApp
	groups   []string
	commands []console.Command
}

func (a *bootingApp) Publishes(_ string, _ map[string]string, groups ...string) {
	a.groups = append(a.groups, groups...)
}
func (a *bootingApp) Commands(commands []console.Command) {
	a.commands = append(a.commands, commands...)
}
func (a *bootingApp) MakeArtisan() console.Artisan { return nil }

func TestRootProviderForwardsRelationshipAndBoot(t *testing.T) {
	provider := &packageapi.ServiceProvider{}
	relationship := provider.Relationship()
	if len(relationship.Bindings) != 1 || relationship.Bindings[0] != packageapi.Binding {
		t.Fatalf("relationship %#v", relationship)
	}
	app := &bootingApp{providerApp: providerApp{Application: testsupport.NewApplication(), configuration: testConfig(t, map[string]any{}), base: t.TempDir()}}
	provider.Boot(app)
	if len(app.commands) == 0 {
		t.Fatal("boot did not register the package commands")
	}
	for _, group := range app.groups {
		if !strings.HasPrefix(group, "skeleton-") {
			t.Fatalf("publication group %q is not package-qualified", group)
		}
	}
}

func TestRootProviderBoundarySupportsOptionalLogResolution(t *testing.T) {
	app := &providerApp{Application: testsupport.NewApplication(), configuration: testConfig(t, nil), base: t.TempDir()}
	if app.MakeLog() != nil {
		t.Fatal("unregistered logger should resolve to nil")
	}
}
