// Package controllers adapts the package service to Goravel HTTP requests and
// JSON responses. Service selection stays with the application container.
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

// GreetingController validates an optional name and renders it through the
// application's current service binding. It retains only the validation limit;
// each request receives a separate form request and resolves its own service.
type GreetingController struct {
	maxNameLength int
}

// NewGreetingController uses maxNameLength for the HTTP name validation rule.
// The caller should pass the value from validated package options; this
// constructor neither validates the limit nor supplies a default for zero.
func NewGreetingController(maxNameLength int) *GreetingController {
	return &GreetingController{maxNameLength: maxNameLength}
}

// Show returns a JSON greeting with status 200 after validating the request.
// Request processing errors produce status 400, field validation and ordinary
// service errors produce status 422, and errors matching contracts.ErrDisabled
// produce status 503. Validation responses include per-field error messages.
//
// The application must have a valid service binding: facade resolution failures
// panic rather than becoming an HTTP error response here.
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
