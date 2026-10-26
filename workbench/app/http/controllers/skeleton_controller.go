package controllers

import (
	"errors"
	stdhttp "net/http"

	"github.com/goravel/framework/contracts/http"

	packageapi "github.com/gorazana/package-skeleton"
	"github.com/gorazana/package-skeleton/workbench/app/services"
)

// SkeletonController receives the application service registered by its
// provider. The service uses the package through the application-local facade.
type SkeletonController struct {
	greetings *services.SkeletonService
}

func NewSkeletonController(greetings *services.SkeletonService) *SkeletonController {
	return &SkeletonController{greetings: greetings}
}

func (c *SkeletonController) Show(ctx http.Context) http.Response {
	message, err := c.greetings.Greet(ctx.Request().Query("name"))
	if err != nil {
		status := stdhttp.StatusUnprocessableEntity
		if errors.Is(err, packageapi.ErrDisabled) {
			status = stdhttp.StatusServiceUnavailable
		}
		return ctx.Response().Json(status, map[string]any{"error": err.Error()})
	}
	return ctx.Response().Json(stdhttp.StatusOK, map[string]any{"message": message})
}
