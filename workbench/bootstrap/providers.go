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
	"github.com/goravel/sqlite"

	skeleton "github.com/elcomware/goravel-package-skeleton"
)

func Providers() []foundation.ServiceProvider {
	return []foundation.ServiceProvider{
		&log.ServiceProvider{},
		&database.ServiceProvider{},
		&sqlite.ServiceProvider{},
		&validation.ServiceProvider{},
		&view.ServiceProvider{},
		&http.ServiceProvider{},
		&route.ServiceProvider{},
		&gin.ServiceProvider{},
		&skeleton.ServiceProvider{},
	}
}
