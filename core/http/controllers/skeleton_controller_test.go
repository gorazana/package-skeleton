package controllers

import (
	"errors"
	stdhttp "net/http"
	"testing"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/validation"
	"github.com/goravel/framework/foundation"

	"github.com/gorazana/package-skeleton/contracts"
	packagerequests "github.com/gorazana/package-skeleton/core/http/requests"
	packageresponses "github.com/gorazana/package-skeleton/core/http/responses"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

// The real Gin request lifecycle runs in the workbench consumer. These tests pin
// the controller's contract: status mapping, payloads and per-request lookup.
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
	name        string
	fields      validation.Errors
	err         error
	received    http.FormRequest
	contentType string
	bindErr     error
	binds       int
	data        map[string]any
}

func (r *fakeRequest) Header(string, ...string) string { return r.contentType }
func (r *fakeRequest) All() map[string]any             { return r.data }
func (r *fakeRequest) Bind(value any) error {
	r.binds++
	if request, ok := value.(*packagerequests.GreetRequest); ok {
		request.Name = r.name
	}
	return r.bindErr
}

func (r *fakeRequest) ValidateRequest(request http.FormRequest) (validation.Errors, error) {
	r.received = request
	if greet, ok := request.(*packagerequests.GreetRequest); ok {
		greet.Name = r.name
	}
	return r.fields, r.err
}

type fakeResponse struct {
	http.ContextResponse
	status int
	body   any
}

func (r *fakeResponse) Json(status int, body any) http.AbortableResponse {
	r.status, r.body = status, body
	return nil
}

type fieldErrors struct{ validation.Errors }

func (fieldErrors) All() map[string]map[string]string {
	return map[string]map[string]string{"name": {"max": "too long"}}
}

type service struct {
	err   error
	names []string
}

func (s *service) Greet(name string) (string, error) {
	s.names = append(s.names, name)
	if s.err != nil {
		return "", s.err
	}
	return "Hi " + name, nil
}

func application(t *testing.T, binding any) {
	t.Helper()
	previous := foundation.App
	app := &foundation.Application{Container: foundation.NewContainer()}
	app.Instance(metadata.Binding, binding)
	foundation.App = app
	t.Cleanup(func() { foundation.App = previous })
}

func show(name string, fields validation.Errors, err error) (*fakeContext, http.Response) {
	ctx := &fakeContext{request: &fakeRequest{name: name, fields: fields, err: err}, response: &fakeResponse{}}
	return ctx, NewSkeletonController(12).Show(ctx)
}

func TestShowReturnsTheResolvedServiceGreeting(t *testing.T) {
	svc := &service{}
	application(t, svc)
	ctx, _ := show("Ada", nil, nil)
	if ctx.response.status != stdhttp.StatusOK {
		t.Fatalf("status %d", ctx.response.status)
	}
	if body, ok := ctx.response.body.(packageresponses.Greeting); !ok || body.Message != "Hi Ada" {
		t.Fatalf("body %#v", ctx.response.body)
	}
	request, ok := ctx.request.received.(*packagerequests.GreetRequest)
	if !ok || request.Rules(nil)["name"] != "string|max:12" {
		t.Fatalf("controller did not validate with its configured limit: %#v", ctx.request.received)
	}
	if len(svc.names) != 1 || svc.names[0] != "Ada" {
		t.Fatalf("service received %v", svc.names)
	}
}

func TestShowMapsFailuresToDistinctStatuses(t *testing.T) {
	cases := []struct {
		name    string
		fields  validation.Errors
		err     error
		service error
		status  int
		message string
		hasKeys bool
	}{
		{"malformed request", nil, errors.New("bad body"), nil, stdhttp.StatusBadRequest, "bad body", false},
		{"invalid fields", fieldErrors{}, nil, nil, stdhttp.StatusUnprocessableEntity, "The request contains invalid fields.", true},
		{"service error", nil, nil, errors.New("name rejected"), stdhttp.StatusUnprocessableEntity, "name rejected", false},
		{"disabled", nil, nil, contracts.ErrDisabled, stdhttp.StatusServiceUnavailable, contracts.ErrDisabled.Error(), false},
		{"wrapped disabled", nil, nil, errors.Join(errors.New("context"), contracts.ErrDisabled), stdhttp.StatusServiceUnavailable, "context\n" + contracts.ErrDisabled.Error(), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &service{err: tc.service}
			application(t, svc)
			ctx, _ := show("Ada", tc.fields, tc.err)
			body, ok := ctx.response.body.(packageresponses.Error)
			if ctx.response.status != tc.status || !ok || body.Error != tc.message || (len(body.Fields) > 0) != tc.hasKeys {
				t.Fatalf("got %d %#v", ctx.response.status, ctx.response.body)
			}
			if (tc.err != nil || tc.fields != nil) && len(svc.names) != 0 {
				t.Fatal("service called for an invalid request")
			}
		})
	}
}

func TestShowResolvesTheBindingForEachRequest(t *testing.T) {
	first := &service{}
	application(t, first)
	controller := NewSkeletonController(12)
	controller.Show(&fakeContext{request: &fakeRequest{name: "a"}, response: &fakeResponse{}})
	second := &service{}
	foundation.App.Instance(metadata.Binding, second)
	foundation.App.Fresh(metadata.Binding)
	controller.Show(&fakeContext{request: &fakeRequest{name: "b"}, response: &fakeResponse{}})
	if len(first.names) != 1 || len(second.names) != 1 {
		t.Fatalf("controller cached a service: first=%v second=%v", first.names, second.names)
	}
}

func TestCreateAcceptsOnlyJSONAndUsesSharedValidation(t *testing.T) {
	for _, tc := range []struct {
		name, contentType string
		bindErr           error
		fields            validation.Errors
		status            int
	}{
		{name: "JSON", contentType: "application/json", status: 200},
		{name: "JSON charset", contentType: "application/json; charset=utf-8", status: 200},
		{name: "noncanonical JSON token", contentType: "Application/JSON", status: 415},
		{name: "missing content type", status: 415},
		{name: "form", contentType: "application/x-www-form-urlencoded", status: 415},
		{name: "broken media type", contentType: "application/json; broken", status: 415},
		{name: "malformed JSON", contentType: "application/json", bindErr: errors.New("malformed body"), status: 400},
		{name: "invalid fields", contentType: "application/json", fields: fieldErrors{}, status: 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &service{}
			application(t, svc)
			request := &fakeRequest{name: "Ada", contentType: tc.contentType, bindErr: tc.bindErr, fields: tc.fields}
			ctx := &fakeContext{request: request, response: &fakeResponse{}}
			NewSkeletonController(12).Create(ctx)
			if ctx.response.status != tc.status {
				t.Fatalf("status=%d body=%#v", ctx.response.status, ctx.response.body)
			}
			if tc.status == 415 && request.binds != 0 {
				t.Fatal("unsupported media type was bound")
			}
			if (tc.status == 415 || tc.bindErr != nil) && request.received != nil {
				t.Fatal("malformed request reached field validation")
			}
			if tc.status != 200 && len(svc.names) > 0 {
				t.Fatal("invalid JSON reached service")
			}
			if tc.status == 200 {
				if body, ok := ctx.response.body.(packageresponses.Greeting); !ok || body.Message != "Hi Ada" {
					t.Fatalf("body=%#v", ctx.response.body)
				}
				if request.received == nil || request.binds != 1 {
					t.Fatal("JSON did not use binding and native form validation")
				}
			}
		})
	}
}

func TestCreateRejectsNullNameBeforeSharedValidation(t *testing.T) {
	svc := &service{}
	application(t, svc)
	request := &fakeRequest{contentType: "application/json", data: map[string]any{"name": nil}}
	ctx := &fakeContext{request: request, response: &fakeResponse{}}
	NewSkeletonController(12).Create(ctx)
	if ctx.response.status != 400 || request.received != nil || len(svc.names) > 0 {
		t.Fatalf("null name accepted: status=%d", ctx.response.status)
	}
}
