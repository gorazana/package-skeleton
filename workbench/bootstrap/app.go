package bootstrap

import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/foundation"

	"github.com/gorazana/package-skeleton/workbench/config"
	"github.com/gorazana/package-skeleton/workbench/routes"
)

// Boot uses the same application builder as a Goravel 1.18 host application.
// The package is registered in Providers; the local module replacement points
// that provider at the package source in the parent directory.
func Boot() contractsfoundation.Application {
	return foundation.Setup().
		WithConfig(config.Boot).
		WithProviders(Providers).
		WithMigrations(Migrations).
		WithRouting(routes.Web).
		WithCallback(registerOptionalPackageMigration).
		Create()
}
