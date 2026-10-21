package routes

import (
	"github.com/goravel/framework/facades"

	"github.com/elcomware/goravel-package-skeleton/workbench/app/http/controllers"
)

func Web() {
	controller := controllers.NewSkeletonController()
	facades.Route().Get("/", controller.Show)
	facades.Route().Get("/skeleton", controller.Show)
}
