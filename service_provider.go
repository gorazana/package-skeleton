package skeleton

import (
	"github.com/goravel/framework/contracts/binding"
	"github.com/goravel/framework/contracts/foundation"

	packageproviders "github.com/elcomware/goravel-package-skeleton/core/providers"
)

// ServiceProvider is the native registration entry point. A defined root type
// keeps the exact Go package identifier in Goravel's provider registry; lifecycle
// implementation stays in core/providers. Its Factory field remains configurable.
type ServiceProvider packageproviders.SkeletonServiceProvider

var _ foundation.ServiceProvider = (*ServiceProvider)(nil)

func (p *ServiceProvider) Relationship() binding.Relationship {
	return (*packageproviders.SkeletonServiceProvider)(p).Relationship()
}

func (p *ServiceProvider) Register(app foundation.Application) {
	(*packageproviders.SkeletonServiceProvider)(p).Register(app)
}

func (p *ServiceProvider) Boot(app foundation.Application) {
	(*packageproviders.SkeletonServiceProvider)(p).Boot(app)
}
