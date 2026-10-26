package unit_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/goravel/framework/config"
	"github.com/goravel/framework/contracts/http"

	packageapi "github.com/gorazana/package-skeleton"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

func testConfig(t *testing.T, values map[string]any) *config.Application {
	t.Helper()
	t.Setenv("APP_KEY", "01234567890123456789012345678901")
	c := config.NewApplication(filepath.Join(t.TempDir(), "absent.env"))
	c.Add("skeleton", values)
	return c
}

func TestPartialConfigOverridesPreserveDefaults(t *testing.T) {
	opts, err := packageapi.LoadOptions(testConfig(t, map[string]any{"greeting": "Bonjour"}))
	if err != nil {
		t.Fatal(err)
	}
	if opts.Greeting != "Bonjour" || !opts.Enabled || !opts.CommandsEnabled || opts.DefaultName != "Goravel" {
		t.Fatalf("partial configuration discarded defaults: %+v", opts)
	}
}

func TestExplicitFalseAndEmptyConfigArePreserved(t *testing.T) {
	opts, err := packageapi.LoadOptions(testConfig(t, map[string]any{
		"enabled": false, "greeting": "", "commands": map[string]any{"enabled": false},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if opts.Enabled || opts.CommandsEnabled || opts.Greeting != "" {
		t.Fatalf("explicit values lost: %+v", opts)
	}
}

func TestConfigRejectsInvalidCommandPrefixAndNameLimit(t *testing.T) {
	for _, values := range []map[string]any{
		{"commands": map[string]any{"prefix": "bad prefix"}},
		{"max_name_length": 0},
		{"resources": map[string]any{"greeting_stub": "../outside"}},
	} {
		if _, err := packageapi.LoadOptions(testConfig(t, values)); err == nil {
			t.Fatalf("accepted invalid config: %#v", values)
		}
	}
}

func TestMissingConfigUsesPackageDefaults(t *testing.T) {
	opts, err := packageapi.LoadOptions(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Greeting != "Hello" || opts.CommandPrefix != "skeleton" || opts.GreetingStub != "skeleton.stub" {
		t.Fatalf("unexpected defaults: %+v", opts)
	}
}

func TestRouteConfigRejectsInvalidMiddleware(t *testing.T) {
	if !metadata.WithHTTP {
		t.Skip("HTTP component was not selected")
	}
	for _, value := range []any{"auth", []string{"auth"}, []any{}, false, 1} {
		_, err := packageapi.LoadOptions(testConfig(t, map[string]any{
			"routes": map[string]any{"middleware": value},
		}))
		if err == nil || !strings.Contains(err.Error(), "skeleton.routes.middleware") {
			t.Errorf("middleware %#v: error = %v, want a routes.middleware configuration error", value, err)
		}
	}
}

func TestRouteConfigRejectsUnsafePrefix(t *testing.T) {
	if !metadata.WithHTTP {
		t.Skip("HTTP component was not selected")
	}
	for _, prefix := range []string{
		"", " example", "example ", "example admin", "example\tadmin", "/example", "example/",
		"example//admin", ".", "..", "example/../admin", "example/./admin", `example\admin`,
		"example?debug=true", "example#fragment", "example/%2e%2e", "example/:id", "example/*rest",
	} {
		t.Run(prefix, func(t *testing.T) {
			_, err := packageapi.LoadOptions(testConfig(t, map[string]any{
				"routes": map[string]any{"enabled": true, "prefix": prefix},
			}))
			if err == nil || !strings.Contains(err.Error(), "skeleton.routes.prefix") {
				t.Fatalf("prefix %q: error = %v, want a routes.prefix configuration error", prefix, err)
			}
		})
	}
}

func TestRouteConfigRejectsNonemptyUnsafePrefixWhenDisabled(t *testing.T) {
	if !metadata.WithHTTP {
		t.Skip("HTTP component was not selected")
	}
	_, err := packageapi.LoadOptions(testConfig(t, map[string]any{
		"routes": map[string]any{"enabled": false, "prefix": "example/../admin"},
	}))
	if err == nil || !strings.Contains(err.Error(), "skeleton.routes.prefix") {
		t.Fatalf("disabled routes accepted an invalid nonempty prefix: %v", err)
	}
}

func TestRouteConfigDefaultsKeepHTTPDisabled(t *testing.T) {
	if !metadata.WithHTTP {
		t.Skip("HTTP component was not selected")
	}
	loaded, err := packageapi.LoadOptions(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, options := range []packageapi.Options{packageapi.DefaultOptions(), loaded} {
		if options.RoutesEnabled || options.RoutePrefix != "skeleton" || options.RouteMiddleware != nil {
			t.Fatalf("HTTP should be opt-in with the package prefix and no middleware: %+v", options)
		}
	}
}

type routeConfigMiddleware struct{ name string }

func (*routeConfigMiddleware) Handle(http.Context)          {}
func (middleware *routeConfigMiddleware) Signature() string { return middleware.name }

func TestRouteConfigOverridesPreserveMiddlewareAndOtherDefaults(t *testing.T) {
	if !metadata.WithHTTP {
		t.Skip("HTTP component was not selected")
	}
	first, second := &routeConfigMiddleware{name: "first"}, &routeConfigMiddleware{name: "second"}
	options, err := packageapi.LoadOptions(testConfig(t, map[string]any{
		"routes": map[string]any{
			"enabled": true, "prefix": "example/admin", "middleware": []http.Middleware{first, second},
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !options.RoutesEnabled || options.RoutePrefix != "example/admin" || len(options.RouteMiddleware) != 2 || options.RouteMiddleware[0] != first || options.RouteMiddleware[1] != second {
		t.Fatalf("route overrides or native middleware order lost: %+v", options)
	}
	if options.Greeting != "Hello" || !options.CommandsEnabled || options.CommandPrefix != "skeleton" {
		t.Fatalf("route overrides changed unrelated package defaults: %+v", options)
	}
}

func TestRouteConfigAllowsMissingAndNilMiddleware(t *testing.T) {
	if !metadata.WithHTTP {
		t.Skip("HTTP component was not selected")
	}
	for _, routes := range []map[string]any{{}, {"middleware": nil}, {"middleware": []http.Middleware(nil)}} {
		options, err := packageapi.LoadOptions(testConfig(t, map[string]any{"routes": routes}))
		if err != nil || options.RouteMiddleware != nil {
			t.Fatalf("optional middleware = %#v, error=%v for routes %#v", options.RouteMiddleware, err, routes)
		}
	}
}

func TestRouteConfigRejectsNilMiddlewareEntries(t *testing.T) {
	if !metadata.WithHTTP {
		t.Skip("HTTP component was not selected")
	}
	for _, example := range []struct {
		name       string
		middleware http.Middleware
	}{
		{name: "nil interface", middleware: nil},
		{name: "typed nil implementation", middleware: (*routeConfigMiddleware)(nil)},
	} {
		t.Run(example.name, func(t *testing.T) {
			middleware := []http.Middleware{&routeConfigMiddleware{name: "valid"}, example.middleware}
			options := packageapi.DefaultOptions()
			options.RouteMiddleware = middleware
			if err := options.Validate(); err == nil || !strings.Contains(err.Error(), "skeleton.routes.middleware[1]") {
				t.Errorf("direct options error = %v, want the invalid middleware index", err)
			}
			_, err := packageapi.LoadOptions(testConfig(t, map[string]any{
				"routes": map[string]any{"middleware": middleware},
			}))
			if err == nil || !strings.Contains(err.Error(), "skeleton.routes.middleware[1]") {
				t.Errorf("loaded options error = %v, want the invalid middleware index", err)
			}
		})
	}
}

func TestRouteConfigAcceptsLiteralPathSegments(t *testing.T) {
	if !metadata.WithHTTP {
		t.Skip("HTTP component was not selected")
	}
	for _, prefix := range []string{"example", "example/admin", "v1/Example_2-admin", "example.v2/admin~preview"} {
		options, err := packageapi.LoadOptions(testConfig(t, map[string]any{
			"routes": map[string]any{"prefix": prefix},
		}))
		if err != nil || options.RoutePrefix != prefix {
			t.Errorf("literal prefix %q: options=%+v, error=%v", prefix, options, err)
		}
	}
}

func TestOmittedHTTPComponentCannotBeEnabled(t *testing.T) {
	if metadata.WithHTTP {
		return
	}
	options := packageapi.DefaultOptions()
	options.RoutesEnabled = true
	if err := options.Validate(); err == nil {
		t.Fatal("omitted HTTP capability silently enabled")
	}
}

func TestDefaultResourceFollowsMetadata(t *testing.T) {
	previous := metadata.Stubs
	t.Cleanup(func() { metadata.Stubs = previous })
	metadata.Stubs = []string{"nested/policy.stub", "other.stub"}
	if got := packageapi.DefaultOptions().GreetingStub; got != "nested/policy.stub" {
		t.Fatalf("default resource = %q", got)
	}
	metadata.Stubs = nil
	if got := packageapi.DefaultOptions().GreetingStub; got != "" {
		t.Fatalf("empty resource collection = %q", got)
	}
}
