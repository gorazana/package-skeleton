// Package middleware contains the HTTP enablement gate for package routes.
// Applications supply their own authentication and authorization middleware.
package middleware

import (
	stdhttp "net/http"

	"github.com/goravel/framework/contracts/http"

	"github.com/elcomware/goravel-package-skeleton/contracts"
	packageresponses "github.com/elcomware/goravel-package-skeleton/core/http/responses"
	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// EnsureEnabled applies the package's configured enablement at the HTTP boundary.
// Authentication or authorization belongs in host-supplied route middleware.
// The zero value rejects requests, and instances do not reload configuration.
type EnsureEnabled struct {
	enabled bool
}

var _ http.Middleware = (*EnsureEnabled)(nil)

// NewEnsureEnabled captures enabled for all requests handled by the middleware.
// Changing application configuration later does not change this instance.
func NewEnsureEnabled(enabled bool) *EnsureEnabled {
	return &EnsureEnabled{enabled: enabled}
}

// Signature returns the package-qualified name used to identify this middleware.
func (*EnsureEnabled) Signature() string { return metadata.Name + ".enabled" }

// Handle continues the middleware chain when enabled. Otherwise it responds with
// status 503 and the disabled-service error message, then aborts the request.
func (m *EnsureEnabled) Handle(ctx http.Context) {
	if !m.enabled {
		_ = ctx.Response().Json(stdhttp.StatusServiceUnavailable, packageresponses.Error{
			Error: contracts.ErrDisabled.Error(),
		}).Abort()
		return
	}
	ctx.Request().Next()
}
