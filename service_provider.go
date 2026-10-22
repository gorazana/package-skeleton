package skeleton

import (
	"github.com/goravel/framework/contracts/binding"
	"github.com/goravel/framework/contracts/foundation"

	packageproviders "github.com/elcomware/goravel-package-skeleton/core/providers"
)

// ServiceProvider is the native registration entry point. A defined root type
// keeps the exact Go package identifier in Goravel's provider registry; lifecycle
// implementation stays in core/providers. Its Factory field remains configurable.
// The zero value selects the default service. Set Factory before registration
// to supply a contracts.Service implementation, and leave it unchanged while the
// application uses the provider.
type ServiceProvider packageproviders.SkeletonServiceProvider

var _ foundation.ServiceProvider = (*ServiceProvider)(nil)

// Relationship declares the package binding and its Config and Route ordering
// dependencies. It does not install a router or another framework provider.
func (p *ServiceProvider) Relationship() binding.Relationship {
	return (*packageproviders.SkeletonServiceProvider)(p).Relationship()
}

// Register installs the lazy service singleton in app. Options are loaded when
// the binding is resolved, and a relative stub path uses app's base directory.
// Register an application override after this method to replace the binding.
func (p *ServiceProvider) Register(app foundation.Application) {
	(*packageproviders.SkeletonServiceProvider)(p).Register(app)
}

// Boot registers publication groups and any configured commands and routes.
// It panics on invalid options, resource-path setup, or enabled route setup.
// Boot does not execute migrations or initialize a database; the host controls
// those operations and must provide an HTTP driver when routes are enabled.
func (p *ServiceProvider) Boot(app foundation.Application) {
	(*packageproviders.SkeletonServiceProvider)(p).Boot(app)
}
