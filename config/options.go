// Package config defines the package's typed options, defaults and validation.
// Loading options reads the host's native configuration without registering or
// replacing its values. The publishable Go stub is an application-owned example.
package config

import (
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"strings"

	contractsconfig "github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/http"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

// Options is the resolved configuration snapshot for one service instance.
// A published config file overrides each key independently; an absent key keeps
// its package default. Explicit false and empty strings are not treated as absent.
// Start from DefaultOptions: the zero value fails Validate. Treat options and
// middleware configuration as immutable after service or route registration.
type Options struct {
	// Enabled allows the default service to render greetings and the package
	// middleware to admit requests. The default is true; it does not control
	// whether commands or routes are registered.
	Enabled bool
	// Greeting is the template's Greeting value. The default is "Hello";
	// an explicitly empty string is permitted.
	Greeting string
	// DefaultName is used when Greet receives an empty or whitespace-only name.
	// The default is "Goravel". It is checked against MaxNameLength at call time.
	DefaultName string
	// MaxNameLength limits the rendered name's UTF-8 rune count, including a
	// substituted DefaultName. Valid values are 1 through 100000; the default is 256.
	MaxNameLength int
	// CommandsEnabled registers the greet and publish commands during provider
	// boot. The default is true, independently of Enabled.
	CommandsEnabled bool
	// CommandPrefix precedes ":greet" and ":publish". The default is "skeleton";
	// it must start with a lowercase letter and use only lowercase letters,
	// digits, underscores and hyphens.
	CommandPrefix string
	// StubPath is the application override directory, defaulting to
	// "stubs/skeleton". Empty selects bundled resources only. The provider
	// resolves relative paths against the host base directory; a standalone
	// service uses the process working directory.
	StubPath string
	// GreetingStub selects a relative, slash-separated resource name, defaulting
	// to "skeleton.stub". A missing application file falls back to the bundled
	// resource with the same name; other read and template errors are returned.
	GreetingStub string
	// RoutesEnabled registers GET and JSON-only POST /<RoutePrefix>/greet during provider boot.
	// The default is false. Enabling it requires a native router and HTTP driver.
	RoutesEnabled bool
	// RoutePrefix is the literal path before /greet, defaulting to "skeleton".
	// Leading or trailing slashes, empty segments, traversal and route parameters
	// are invalid. Empty is accepted only while RoutesEnabled is false.
	RoutePrefix string
	// RouteMiddleware contains host-owned middleware instances, in execution
	// order after the package's enablement middleware. The default is nil.
	// LoadOptions retains the supplied slice; nil entries are invalid.
	RouteMiddleware []http.Middleware
}

// DefaultOptions returns valid options without consulting the host application.
// Greetings and commands are enabled; routes are disabled. String defaults,
// input limits and resource paths are documented on the Options fields.
func DefaultOptions() Options {
	stub := ""
	if len(metadata.Stubs) > 0 {
		stub = metadata.Stubs[0]
	}
	return Options{
		Enabled: true, Greeting: "Hello", DefaultName: "Goravel", MaxNameLength: 256,
		CommandsEnabled: true, CommandPrefix: metadata.Name,
		StubPath: "stubs/" + metadata.Name, GreetingStub: stub,
		RoutesEnabled: false, RoutePrefix: metadata.Name,
	}
}

// LoadOptions reads the host's native Goravel configuration without replacing
// its configuration map or mutating application state.
// A nil c uses DefaultOptions. Scalar values use the native typed getters;
// routes.middleware, when present, must be []http.Middleware. Invalid middleware
// types and Validate failures return an error with the options loaded so far.
// The caller must treat an errored result as unusable.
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

// Validate checks command naming, the name-length bound, resource-name syntax,
// route-prefix syntax and non-nil middleware entries. These checks also apply
// when the service is disabled; an empty route prefix is allowed only when
// routes are disabled. It does not read stubs, parse templates, open a database,
// or check that a router or resource file exists. Options is not modified.
func (o Options) Validate() error {
	if o.RoutesEnabled && !metadata.WithHTTP {
		return fmt.Errorf("%s HTTP component was not included by the package author", metadata.Name)
	}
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
