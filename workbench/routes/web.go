package routes

import (
	"github.com/goravel/framework/facades"

	"github.com/elcomware/goravel-package-skeleton/workbench/app/http/controllers"
	"github.com/elcomware/goravel-package-skeleton/workbench/app/services"
)

func Web() {
	instance, err := facades.App().Make(services.GreetingBinding)
	if err != nil {
		panic(err)
	}
	controller := controllers.NewSkeletonController(instance.(*services.GreetingService))
	facades.Route().Get("/", controller.Show)
	facades.Route().Get("/skeleton", controller.Show)
}
