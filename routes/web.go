// Package routes registers the package's optional HTTP surface.
package routes

import (
	"fmt"
	"reflect"

	"github.com/goravel/framework/contracts/http"
	contractsroute "github.com/goravel/framework/contracts/route"
	frameworkroute "github.com/goravel/framework/route"

	packageconfig "github.com/elcomware/goravel-package-skeleton/config"
	packagecontrollers "github.com/elcomware/goravel-package-skeleton/core/http/controllers"
	packagemiddleware "github.com/elcomware/goravel-package-skeleton/core/http/middleware"
	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// Register is called by the package provider after the application's providers
// have registered. Disabled routes need no router or HTTP driver.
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

	controller := packagecontrollers.NewGreetingController(options.MaxNameLength)
	middleware := make([]http.Middleware, 0, 1+len(options.RouteMiddleware))
	middleware = append(middleware, packagemiddleware.NewEnsureEnabled(options.Enabled))
	middleware = append(middleware, options.RouteMiddleware...)
	router.Prefix(options.RoutePrefix).Middleware(middleware...).Group(func(group contractsroute.Router) {
		group.Get("/greet", controller.Show).Name(metadata.Name + ".greet")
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
