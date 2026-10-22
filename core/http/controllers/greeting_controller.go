package controllers

import (
	"errors"
	stdhttp "net/http"

	"github.com/goravel/framework/contracts/http"

	"github.com/elcomware/goravel-package-skeleton/contracts"
	packagerequests "github.com/elcomware/goravel-package-skeleton/core/http/requests"
	packageresponses "github.com/elcomware/goravel-package-skeleton/core/http/responses"
	packagefacades "github.com/elcomware/goravel-package-skeleton/facades"
)

type GreetingController struct {
	maxNameLength int
}

func NewGreetingController(maxNameLength int) *GreetingController {
	return &GreetingController{maxNameLength: maxNameLength}
}

func (c *GreetingController) Show(ctx http.Context) http.Response {
	request := packagerequests.NewGreetRequest(c.maxNameLength)
	validationErrors, err := ctx.Request().ValidateRequest(request)
	if err != nil {
		return ctx.Response().Json(stdhttp.StatusBadRequest, packageresponses.Error{Error: err.Error()})
	}
	if validationErrors != nil {
		return ctx.Response().Json(stdhttp.StatusUnprocessableEntity, packageresponses.Error{
			Error: "The request contains invalid fields.", Fields: validationErrors.All(),
		})
	}

	// Resolve per request: an application may replace and refresh the binding
	// after routes have been registered. The controller caches no service.
	message, err := packagefacades.Skeleton().Greet(request.Name)
	if err != nil {
		status := stdhttp.StatusUnprocessableEntity
		if errors.Is(err, contracts.ErrDisabled) {
			status = stdhttp.StatusServiceUnavailable
		}
		return ctx.Response().Json(status, packageresponses.Error{Error: err.Error()})
	}
	return ctx.Response().Json(stdhttp.StatusOK, packageresponses.Greeting{Message: message})
}
