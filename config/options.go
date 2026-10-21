package config

import (
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"strings"

	contractsconfig "github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/http"

	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// Options is the resolved configuration snapshot for one service instance.
// A published config file overrides each key independently; an absent key keeps
// its package default. Explicit false and empty strings are not treated as absent.
type Options struct {
	Enabled         bool
	Greeting        string
	DefaultName     string
	MaxNameLength   int
	CommandsEnabled bool
	CommandPrefix   string
	StubPath        string
	GreetingStub    string
	RoutesEnabled   bool
	RoutePrefix     string
	RouteMiddleware []http.Middleware
}

func DefaultOptions() Options {
	return Options{
		Enabled: true, Greeting: "Hello", DefaultName: "Goravel", MaxNameLength: 256,
		CommandsEnabled: true, CommandPrefix: metadata.Name,
		StubPath: "stubs/" + metadata.Name, GreetingStub: "greeting.stub",
		RoutesEnabled: false, RoutePrefix: metadata.Name,
	}
}

// LoadOptions reads the host's native Goravel configuration without replacing
// its configuration map or mutating application state.
func LoadOptions(c contractsconfig.Config) (Options, error) {
	o := DefaultOptions()
	if c != nil {
		key := metadata.Name + "."
		o.Enabled = c.GetBool(key+"enabled", o.Enabled)
		o.Greeting = c.GetString(key+"greeting", o.Greeting)
		o.DefaultName = c.GetString(key+"default_name", o.DefaultName)
		o.MaxNameLength = c.GetInt(key+"max_name_length", o.MaxNameLength)
		o.CommandsEnabled = c.GetBool(key+"commands.enabled", o.CommandsEnabled)
		o.CommandPrefix = c.GetString(key+"commands.prefix", o.CommandPrefix)
		o.StubPath = c.GetString(key+"paths.stubs", o.StubPath)
		o.GreetingStub = c.GetString(key+"resources.greeting_stub", o.GreetingStub)
		o.RoutesEnabled = c.GetBool(key+"routes.enabled", o.RoutesEnabled)
		o.RoutePrefix = c.GetString(key+"routes.prefix", o.RoutePrefix)
		if value := c.Get(key + "routes.middleware"); value != nil {
			middleware, ok := value.([]http.Middleware)
			if !ok {
				return o, fmt.Errorf("%s.routes.middleware must be []http.Middleware", metadata.Name)
			}
			o.RouteMiddleware = middleware
		}
	}
	return o, o.Validate()
}

var commandPrefix = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
var routeSegment = regexp.MustCompile(`^[A-Za-z0-9._~-]+$`)

func (o Options) Validate() error {
	if !commandPrefix.MatchString(o.CommandPrefix) {
		return fmt.Errorf("%s.commands.prefix must start with a lowercase letter and contain only lowercase letters, digits, hyphens or underscores", metadata.Name)
	}
	if o.MaxNameLength < 1 || o.MaxNameLength > 100000 {
		return fmt.Errorf("%s.max_name_length must be between 1 and 100000", metadata.Name)
	}
	if !fs.ValidPath(o.GreetingStub) || o.GreetingStub == "." || strings.Contains(o.GreetingStub, `\`) {
		return fmt.Errorf("%s.resources.greeting_stub must be a relative resource name without traversal", metadata.Name)
	}
	// Legacy keyed Options omit the newer route fields. An empty prefix is
	// harmless while HTTP is disabled; an explicitly supplied prefix is checked.
	if o.RoutesEnabled || o.RoutePrefix != "" {
		for _, segment := range strings.Split(o.RoutePrefix, "/") {
			if segment == "." || segment == ".." || !routeSegment.MatchString(segment) {
				return fmt.Errorf("%s.routes.prefix must be a non-empty path of literal segments without whitespace, leading/trailing slashes, traversal, or URL parameters", metadata.Name)
			}
		}
	}
	for index, middleware := range o.RouteMiddleware {
		if nilMiddleware(middleware) {
			return fmt.Errorf("%s.routes.middleware[%d] must not be nil", metadata.Name, index)
		}
	}
	return nil
}

func nilMiddleware(middleware http.Middleware) bool {
	value := reflect.ValueOf(middleware)
	switch value.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
