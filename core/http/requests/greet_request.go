// Package requests contains the package's native Goravel form requests.
package requests

import (
	"strconv"
	"strings"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/validation"
)

// GreetRequest validates and binds the optional name before calling a service.
// Domain services also validate their inputs because console and application
// callers do not pass through this HTTP boundary.
type GreetRequest struct {
	Name string `form:"name" json:"name"`

	maxNameLength int
}

var _ http.FormRequest = (*GreetRequest)(nil)
var _ http.FormRequestWithPrepareForValidation = (*GreetRequest)(nil)

func NewGreetRequest(maxNameLength int) *GreetRequest {
	return &GreetRequest{maxNameLength: maxNameLength}
}

// Authorize leaves access policy to the host's configured route middleware.
// The example route is disabled until the host explicitly enables it.
func (*GreetRequest) Authorize(http.Context) error { return nil }

func (r *GreetRequest) Rules(http.Context) map[string]any {
	return map[string]any{"name": "string|max:" + strconv.Itoa(r.maxNameLength)}
}

func (*GreetRequest) PrepareForValidation(_ http.Context, data validation.Data) error {
	value, exists := data.Get("name")
	if !exists {
		return nil
	}
	// Preserve malformed values such as repeated query parameters for the
	// string rule to reject; a coercing filter could turn them into valid text.
	if name, ok := value.(string); ok {
		return data.Set("name", strings.TrimSpace(name))
	}
	return nil
}
