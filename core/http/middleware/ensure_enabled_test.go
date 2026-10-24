package middleware

import (
	stdhttp "net/http"
	"testing"

	"github.com/goravel/framework/contracts/http"

	"github.com/gorazana/package-skeleton/contracts"
	packageresponses "github.com/gorazana/package-skeleton/core/http/responses"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

// The alias names the embedded field so it does not collide with the
// interface's own Context method.
type httpContext = http.Context

type fakeContext struct {
	httpContext
	request  *fakeRequest
	response *fakeResponse
}

func (c *fakeContext) Request() http.ContextRequest   { return c.request }
func (c *fakeContext) Response() http.ContextResponse { return c.response }

type fakeRequest struct {
	http.ContextRequest
	next int
}

func (r *fakeRequest) Next() { r.next++ }

type fakeResponse struct {
	http.ContextResponse
	status  int
	body    any
	aborted int
}

func (r *fakeResponse) Json(status int, body any) http.AbortableResponse {
	r.status, r.body = status, body
	return abortable{r}
}

type abortable struct{ response *fakeResponse }

func (a abortable) Abort() error { a.response.aborted++; return nil }
func (abortable) Render() error  { return nil }

func TestEnsureEnabledGatesTheChain(t *testing.T) {
	enabled := &fakeContext{request: &fakeRequest{}, response: &fakeResponse{}}
	NewEnsureEnabled(true).Handle(enabled)
	if enabled.request.next != 1 || enabled.response.status != 0 {
		t.Fatalf("enabled middleware: next=%d status=%d", enabled.request.next, enabled.response.status)
	}
	for name, middleware := range map[string]*EnsureEnabled{"disabled": NewEnsureEnabled(false), "zero value": {}} {
		ctx := &fakeContext{request: &fakeRequest{}, response: &fakeResponse{}}
		middleware.Handle(ctx)
		body, ok := ctx.response.body.(packageresponses.Error)
		if ctx.request.next != 0 || ctx.response.aborted != 1 || ctx.response.status != stdhttp.StatusServiceUnavailable || !ok || body.Error != contracts.ErrDisabled.Error() {
			t.Fatalf("%s: next=%d aborted=%d status=%d body=%#v", name, ctx.request.next, ctx.response.aborted, ctx.response.status, ctx.response.body)
		}
	}
	if got := NewEnsureEnabled(true).Signature(); got != metadata.Name+".enabled" {
		t.Fatalf("signature %q", got)
	}
}
