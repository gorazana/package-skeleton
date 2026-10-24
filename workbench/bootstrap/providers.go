package bootstrap

import (
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/database"
	"github.com/goravel/framework/http"
	"github.com/goravel/framework/log"
	"github.com/goravel/framework/route"
	"github.com/goravel/framework/validation"
	"github.com/goravel/framework/view"
	"github.com/goravel/gin"
	"github.com/goravel/postgres"
	"github.com/goravel/sqlite"

	packageapi "github.com/gorazana/package-skeleton"
	"github.com/gorazana/package-skeleton/workbench/app/providers"
)

func Providers() []foundation.ServiceProvider {
	return []foundation.ServiceProvider{
		&log.ServiceProvider{},
		&database.ServiceProvider{},
		&sqlite.ServiceProvider{},
		&postgres.ServiceProvider{},
		&validation.ServiceProvider{},
		&view.ServiceProvider{},
		&http.ServiceProvider{},
		&route.ServiceProvider{},
		&gin.ServiceProvider{},
		&packageapi.ServiceProvider{},
		&providers.AppServiceProvider{},
	}
}
