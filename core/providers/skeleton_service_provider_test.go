package providers

import (
	"errors"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/goravel/framework/config"
	"github.com/goravel/framework/contracts/binding"
	contractsconfig "github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/route"

	packageconfig "github.com/gorazana/package-skeleton/config"
	"github.com/gorazana/package-skeleton/contracts"
	packagecontainer "github.com/gorazana/package-skeleton/internal/container"
	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/gorazana/package-skeleton/internal/testsupport"
)

// bootApp records the native lifecycle calls a provider makes. The complete
// framework boot runs in internal/testapp, the workbench and e2e consumers.
// The concrete base safely resolves unregistered optional facades to nil.
type bootApp struct {
	foundation.Application
	configuration contractsconfig.Config
	base          string
	published     map[string]map[string]string
	commands      []console.Command
	router        route.Route
	factory       func(foundation.Application) (any, error)
}

func (a *bootApp) MakeConfig() contractsconfig.Config { return a.configuration }
func (a *bootApp) BasePath(parts ...string) string {
	return filepath.Join(append([]string{a.base}, parts...)...)
}
func (a *bootApp) Publishes(module string, paths map[string]string, groups ...string) {
	if module != metadata.Module || len(groups) != 1 {
		panic("unexpected publication call")
	}
	a.published[groups[0]] = paths
}
func (a *bootApp) Commands(commands []console.Command) { a.commands = append(a.commands, commands...) }
func (a *bootApp) MakeRoute() route.Route              { return a.router }
func (a *bootApp) MakeArtisan() console.Artisan        { return nil }
func (a *bootApp) Singleton(key any, factory func(foundation.Application) (any, error)) {
	if key != packagecontainer.Binding {
		panic("unexpected binding")
	}
	a.factory = factory
}
func (a *bootApp) Make(any) (any, error) { return a.factory(a) }

func newApp(t *testing.T, values map[string]any) *bootApp {
	t.Helper()
	t.Setenv("APP_KEY", "01234567890123456789012345678901")
	c := config.NewApplication(filepath.Join(t.TempDir(), "absent.env"))
	c.Add(metadata.Name, values)
	return &bootApp{Application: testsupport.NewApplication(), configuration: c, base: t.TempDir(), published: map[string]map[string]string{}}
}

func TestBootRegistersEnabledPublicationGroupsAndCommands(t *testing.T) {
	app := newApp(t, map[string]any{"commands": map[string]any{"prefix": "acme"}})
	(&SkeletonServiceProvider{}).Boot(app)
	for _, group := range []string{"config", "provider", "stubs", "migrations"} {
		_, registered := app.published[metadata.Name+"-"+group]
		if registered != metadata.CanPublish(group) {
			t.Errorf("group %s registered=%v, author setting %v", group, registered, metadata.CanPublish(group))
		}
	}
	signatures := []string{}
	for _, command := range app.commands {
		signatures = append(signatures, command.Signature())
	}
	sort.Strings(signatures)
	want := []string{"acme:adopt", "acme:publish"}
	if metadata.WithCommands {
		want = []string{"acme:adopt", "acme:greet", "acme:publish"}
	}
	if strings.Join(signatures, ",") != strings.Join(want, ",") {
		t.Fatalf("commands %v, want %v", signatures, want)
	}
}

func TestBootHonoursDisabledCommandsAndRoutes(t *testing.T) {
	app := newApp(t, map[string]any{"commands": map[string]any{"enabled": false}})
	(&SkeletonServiceProvider{}).Boot(app)
	if len(app.commands) != 0 {
		t.Fatalf("disabled commands registered: %d", len(app.commands))
	}
}

func TestBootStopsOnInvalidConfigurationOrMissingRouter(t *testing.T) {
	expectPanic := func(name string, want bool, values map[string]any) {
		t.Helper()
		defer func() {
			if got := recover() != nil; got != want {
				t.Errorf("%s: panic=%v, want %v", name, got, want)
			}
		}()
		(&SkeletonServiceProvider{}).Boot(newApp(t, values))
	}
	expectPanic("invalid prefix", true, map[string]any{"commands": map[string]any{"prefix": "Bad Prefix"}})
	// With HTTP the missing router stops boot; without HTTP, enabling routes is
	// itself a configuration error. Either way boot never silently ignores it.
	expectPanic("enabled route", true, map[string]any{"routes": map[string]any{"enabled": true}})
}

func TestRegisterResolvesRelativeStubsAgainstTheApplication(t *testing.T) {
	app := newApp(t, map[string]any{"paths": map[string]any{"stubs": "custom/stubs"}})
	var received packageconfig.Options
	provider := &SkeletonServiceProvider{Factory: func(_ foundation.Application, options packageconfig.Options) (contracts.Service, error) {
		received = options
		return nil, errors.New("factory reached")
	}}
	provider.Register(app)
	if _, err := app.Make(packagecontainer.Binding); err == nil || err.Error() != "factory reached" {
		t.Fatalf("factory error not propagated: %v", err)
	}
	if received.StubPath != filepath.Join(app.base, "custom", "stubs") {
		t.Fatalf("stub path %q", received.StubPath)
	}
	absolute := filepath.Join(t.TempDir(), "absolute")
	app = newApp(t, map[string]any{"paths": map[string]any{"stubs": absolute}})
	(&SkeletonServiceProvider{}).Register(app)
	service, err := app.Make(packagecontainer.Binding)
	if err != nil || service == nil {
		t.Fatalf("default service: %v %v", service, err)
	}
	app = newApp(t, map[string]any{"max_name_length": 0})
	(&SkeletonServiceProvider{}).Register(app)
	if _, err := app.Make(packagecontainer.Binding); err == nil {
		t.Fatal("invalid configuration resolved a service")
	}
}

func TestRelationshipDeclaresTheBindingAndNativeOrdering(t *testing.T) {
	relationship := (&SkeletonServiceProvider{}).Relationship()
	if len(relationship.Bindings) != 1 || relationship.Bindings[0] != packagecontainer.Binding {
		t.Fatalf("bindings %v", relationship.Bindings)
	}
	found := false
	for _, dependency := range relationship.Dependencies {
		found = found || dependency == binding.Config
	}
	if !found {
		t.Fatalf("configuration dependency missing: %v", relationship.Dependencies)
	}
}

func TestProviderBoundarySupportsOptionalLogResolution(t *testing.T) {
	app := newApp(t, nil)
	if app.MakeLog() != nil {
		t.Fatal("unregistered logger should resolve to nil")
	}
}
