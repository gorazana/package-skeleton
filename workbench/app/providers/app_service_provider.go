package providers

import (
	"github.com/goravel/framework/contracts/binding"
	"github.com/goravel/framework/contracts/foundation"

	packageapi "github.com/elcomware/goravel-package-skeleton"
	"github.com/elcomware/goravel-package-skeleton/workbench/app/services"
)

// AppServiceProvider owns application bindings; the package provider continues
// to own the package service and its configurable implementation.
type AppServiceProvider struct{}

var _ foundation.ServiceProviderWithRelations = (*AppServiceProvider)(nil)

func (*AppServiceProvider) Relationship() binding.Relationship {
	return binding.Relationship{
		Bindings:     []string{services.GreetingBinding},
		Dependencies: []string{packageapi.Binding},
	}
}

func (*AppServiceProvider) Register(app foundation.Application) {
	app.Singleton(services.GreetingBinding, func(foundation.Application) (any, error) {
		return &services.GreetingService{}, nil
	})
}

func (*AppServiceProvider) Boot(foundation.Application) {}
