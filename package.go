// Package skeleton provides the public entry points for a configurable Goravel
// extension. Register ServiceProvider in the host application, then use Resolve
// or the facades package to obtain its selected contracts.Service implementation.
// The host owns the container lifecycle and can replace the default binding.
//
// New constructs a standalone greeting service without registering it in an
// application. Begin with DefaultOptions when supplying options directly; the
// zero Options value is not valid. Optional HTTP and persistence examples live
// in routes and core, and schema changes require explicit host migration work.
package skeleton

import (
	contractsconfig "github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/foundation"

	packageconfig "github.com/elcomware/goravel-package-skeleton/config"
	"github.com/elcomware/goravel-package-skeleton/contracts"
	packageservices "github.com/elcomware/goravel-package-skeleton/core/services"
	packagecontainer "github.com/elcomware/goravel-package-skeleton/internal/container"
)

// Binding is the Goravel container key used by Resolve, the package facade and
// ServiceProvider. Application replacements must implement contracts.Service.
const Binding = packagecontainer.Binding

// Options aliases the typed configuration in packageconfig.Options.
// Use DefaultOptions as the starting point for application overrides.
type Options = packageconfig.Options

// Service aliases the default greeting implementation in packageservices.Service.
// Depend on contracts.Service when application replacement is intended.
type Service = packageservices.Service

// ErrDisabled is returned by the default service when Options.Enabled is false.
// It is the same sentinel as contracts.ErrDisabled and supports errors.Is checks.
var ErrDisabled = contracts.ErrDisabled

// DefaultOptions returns the package defaults: enabled greetings and commands,
// a 256-rune name limit, application stub lookup, and disabled package routes.
// It does not read application configuration or open resources.
func DefaultOptions() Options {
	return packageconfig.DefaultOptions()
}

// LoadOptions reads individual package keys from configuration and validates
// the resulting options. A nil configuration uses DefaultOptions. Missing keys
// retain defaults; explicit false and empty strings remain explicit. On error,
// the returned options must not be used to construct or register integrations.
func LoadOptions(configuration contractsconfig.Config) (Options, error) {
	return packageconfig.LoadOptions(configuration)
}

// New validates options and returns the default contracts.Service implementation.
// It neither binds a singleton nor reads templates; resource and template errors
// are reported by Greet. A relative StubPath is relative to the working directory
// here, whereas ServiceProvider resolves it against the application's base path.
// Invalid options return a nil service and a validation error.
func New(options Options) (contracts.Service, error) {
	return packageservices.New(options)
}

// Resolve obtains the application's current Binding as a contracts.Service.
// It returns an error for a nil application, failed container resolution, or a
// nil or incompatible binding. Container errors are wrapped with resolution
// context. Resolve keeps no additional cache; Goravel owns singleton reuse.
// After replacing an already resolved binding, refresh it through app.Fresh.
func Resolve(app foundation.Application) (contracts.Service, error) {
	return packagecontainer.Resolve(app)
}
