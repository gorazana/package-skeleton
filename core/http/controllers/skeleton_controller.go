// Package controllers adapts the package service to Goravel HTTP requests and
// JSON responses. Service selection stays with the application container.
package controllers

import (
	"errors"
	"mime"
	stdhttp "net/http"
	"strings"

	"github.com/goravel/framework/contracts/http"

	"github.com/gorazana/package-skeleton/contracts"
	packagerequests "github.com/gorazana/package-skeleton/core/http/requests"
	packageresponses "github.com/gorazana/package-skeleton/core/http/responses"
	packagefacades "github.com/gorazana/package-skeleton/facades"
)

// SkeletonController validates an optional name and renders it through the
// application's current service binding. It retains only the validation limit;
// each request receives a separate form request and resolves its own service.
type SkeletonController struct {
	maxNameLength int
}

// NewSkeletonController uses maxNameLength for the HTTP name validation rule.
// The caller should pass the value from validated package options; this
// constructor neither validates the limit nor supplies a default for zero.
func NewSkeletonController(maxNameLength int) *SkeletonController {
	return &SkeletonController{maxNameLength: maxNameLength}
}

// Show returns a JSON greeting with status 200 after validating the request.
// Request processing errors produce status 400, field validation and ordinary
// service errors produce status 422, and errors matching contracts.ErrDisabled
// produce status 503. Validation responses include per-field error messages.
//
// The application must have a valid service binding: facade resolution failures
// panic rather than becoming an HTTP error response here.
func (c *SkeletonController) Show(ctx http.Context) http.Response {
	return c.respond(ctx, packagerequests.NewGreetRequest(c.maxNameLength))
}

// Create requires the canonical lowercase application/json token accepted by
// the native adapter, allows media type parameters, and rejects
// malformed JSON or a non-string name before the shared native validation path.
func (c *SkeletonController) Create(ctx http.Context) http.Response {
	input := ctx.Request()
	contentType := input.Header("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	token, _, _ := strings.Cut(contentType, ";")
	if err != nil || mediaType != "application/json" || token != "application/json" {
		return ctx.Response().Json(stdhttp.StatusUnsupportedMediaType, packageresponses.Error{Error: "Content-Type must be application/json."})
	}
	request := packagerequests.NewGreetRequest(c.maxNameLength)
	if err := input.Bind(request); err != nil {
		return ctx.Response().Json(stdhttp.StatusBadRequest, packageresponses.Error{Error: "The body must be valid JSON with a string name."})
	}
	// encoding/json accepts null for a string target. The native request's cached
	// data retains its original type, so reject it along with other non-strings.
	if name, exists := input.All()["name"]; exists {
		if _, ok := name.(string); !ok {
			return ctx.Response().Json(stdhttp.StatusBadRequest, packageresponses.Error{Error: "The JSON name must be a string."})
		}
	}
	return c.respond(ctx, request)
}

func (c *SkeletonController) respond(ctx http.Context, request *packagerequests.GreetRequest) http.Response {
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
