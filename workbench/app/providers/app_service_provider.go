package providers

import (
	"github.com/goravel/framework/contracts/binding"
	"github.com/goravel/framework/contracts/foundation"

	packageapi "github.com/gorazana/package-skeleton"
	"github.com/gorazana/package-skeleton/workbench/app/services"
)

// AppServiceProvider owns application bindings; the package provider continues
// to own the package service and its configurable implementation.
type AppServiceProvider struct{}

var _ foundation.ServiceProviderWithRelations = (*AppServiceProvider)(nil)

func (*AppServiceProvider) Relationship() binding.Relationship {
	return binding.Relationship{
		Bindings:     []string{services.SkeletonBinding},
		Dependencies: []string{packageapi.Binding},
	}
}

func (*AppServiceProvider) Register(app foundation.Application) {
	app.Singleton(services.SkeletonBinding, func(foundation.Application) (any, error) {
		return &services.SkeletonService{}, nil
	})
}

func (*AppServiceProvider) Boot(foundation.Application) {}
