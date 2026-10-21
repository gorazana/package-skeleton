package controllers

import (
	"errors"
	stdhttp "net/http"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	skeleton "github.com/elcomware/goravel-package-skeleton"
)

// SkeletonController demonstrates using the package from a native Goravel
// controller. The application container supplies its configured implementation.
type SkeletonController struct{}

func NewSkeletonController() *SkeletonController {
	return &SkeletonController{}
}

func (c *SkeletonController) Show(ctx http.Context) http.Response {
	service, err := skeleton.Resolve(facades.App())
	if err != nil {
		return ctx.Response().Json(stdhttp.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	message, err := service.Greet(ctx.Request().Query("name"))
	if err != nil {
		status := stdhttp.StatusUnprocessableEntity
		if errors.Is(err, skeleton.ErrDisabled) {
			status = stdhttp.StatusServiceUnavailable
		}
		return ctx.Response().Json(status, map[string]any{"error": err.Error()})
	}
	return ctx.Response().Json(stdhttp.StatusOK, map[string]any{"message": message})
}
