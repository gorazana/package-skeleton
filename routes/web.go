// Package routes registers the package's optional HTTP surface.
package routes

import (
	"fmt"
	"reflect"

	"github.com/goravel/framework/contracts/http"
	contractsroute "github.com/goravel/framework/contracts/route"
	frameworkroute "github.com/goravel/framework/route"

	packageconfig "github.com/gorazana/package-skeleton/config"
	packagecontrollers "github.com/gorazana/package-skeleton/core/http/controllers"
	packagemiddleware "github.com/gorazana/package-skeleton/core/http/middleware"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

// Register adds GET and JSON-only POST /<RoutePrefix>/greet. Their names are
// "skeleton.greet" and "skeleton.greet.json". The
// package enablement middleware runs before the supplied RouteMiddleware;
// authentication and authorization remain the host application's responsibility.
// The provider calls Register during Boot after dependencies are available.
//
// Disabled routes return nil without validating options or requiring a router.
// Enabled routes return an error for invalid options or an unavailable router
// or native HTTP driver. Call Register once per router during startup: it does
// not detect or remove registrations from earlier calls.
func Register(router contractsroute.Router, options packageconfig.Options) error {
	if !options.RoutesEnabled {
		return nil
	}
	if err := options.Validate(); err != nil {
		return err
	}
	if missingRouter(router) {
		return fmt.Errorf("%s.routes.enabled requires the Goravel Route provider and a configured HTTP driver", metadata.Name)
	}

	controller := packagecontrollers.NewSkeletonController(options.MaxNameLength)
	middleware := make([]http.Middleware, 0, 1+len(options.RouteMiddleware))
	middleware = append(middleware, packagemiddleware.NewEnsureEnabled(options.Enabled))
	middleware = append(middleware, options.RouteMiddleware...)
	router.Prefix(options.RoutePrefix).Middleware(middleware...).Group(func(group contractsroute.Router) {
		group.Get("/greet", controller.Show).Name(metadata.Name + ".greet")
		group.Post("/greet", controller.Create).Name(metadata.Name + ".greet.json")
	})
	return nil
}

func missingRouter(router contractsroute.Router) bool {
	if router == nil {
		return true
	}
	value := reflect.ValueOf(router)
	if value.Kind() == reflect.Pointer && value.IsNil() {
		return true
	}
	// The native Route provider permits an empty driver while an application
	// installs dependencies. An enabled package route must report that clearly.
	if native, ok := router.(*frameworkroute.Route); ok {
		return native.Route == nil
	}
	return false
}
