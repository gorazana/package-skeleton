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
type EnsureEnabled struct {
	enabled bool
}

var _ http.Middleware = (*EnsureEnabled)(nil)

func NewEnsureEnabled(enabled bool) *EnsureEnabled {
	return &EnsureEnabled{enabled: enabled}
}

func (*EnsureEnabled) Signature() string { return metadata.Name + ".enabled" }

func (m *EnsureEnabled) Handle(ctx http.Context) {
	if !m.enabled {
		_ = ctx.Response().Json(stdhttp.StatusServiceUnavailable, packageresponses.Error{
			Error: contracts.ErrDisabled.Error(),
		}).Abort()
		return
	}
	ctx.Request().Next()
}
