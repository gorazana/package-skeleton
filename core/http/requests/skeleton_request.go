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
// callers do not pass through this HTTP boundary. Construct a new instance for
// each request: binding mutates Name, so instances must not be shared by requests.
type GreetRequest struct {
	// Name receives the trimmed string supplied in the form or JSON payload.
	// An absent or blank name is left for the service's default-name policy.
	Name string `form:"name" json:"name"`

	maxNameLength int
}

var _ http.FormRequest = (*GreetRequest)(nil)
var _ http.FormRequestWithPrepareForValidation = (*GreetRequest)(nil)

// NewGreetRequest sets the maximum used in the name validation rule. Pass the
// value from validated package options; the constructor does not validate it or
// substitute a default for zero.
func NewGreetRequest(maxNameLength int) *GreetRequest {
	return &GreetRequest{maxNameLength: maxNameLength}
}

// Authorize leaves access policy to the host's configured route middleware.
// The example route is disabled until the host explicitly enables it.
func (*GreetRequest) Authorize(http.Context) error { return nil }

// Rules requires a supplied name to be a string within the configured maximum.
// The name is optional; selection of a default name belongs to the service.
func (r *GreetRequest) Rules(http.Context) map[string]any {
	return map[string]any{"name": "string|max:" + strconv.Itoa(r.maxNameLength)}
}

// PrepareForValidation trims surrounding whitespace from a string name before
// validation and binding. Missing and non-string values are left unchanged so
// validation can reject malformed input without coercion. A failure to store the
// trimmed value is returned to the request validator.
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
