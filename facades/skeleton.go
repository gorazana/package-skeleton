// Package facades provides native Goravel access to the package service.
package facades

import (
	frameworkfacades "github.com/goravel/framework/facades"

	"github.com/elcomware/goravel-package-skeleton/contracts"
	packagecontainer "github.com/elcomware/goravel-package-skeleton/internal/container"
)

// Skeleton returns the service from Goravel's current application container.
// The container owns its singleton lifecycle; this facade keeps no cached copy.
// It panics with the resolution error when the provider or binding is invalid.
// Use the root package's Resolve(app) to handle resolution errors explicitly.
// After replacing a resolved singleton, call app.Fresh with the package binding
// so subsequent lookups use the replacement. The returned implementation is
// shared according to its host registration; this call creates no request scope.
func Skeleton() contracts.Service {
	service, err := packagecontainer.Resolve(frameworkfacades.App())
	if err != nil {
		panic(err)
	}
	return service
}
