package routes

import (
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/http"
	contractsroute "github.com/goravel/framework/contracts/route"
	frameworkroute "github.com/goravel/framework/route"

	packageconfig "github.com/gorazana/package-skeleton/config"
	packagemiddleware "github.com/gorazana/package-skeleton/core/http/middleware"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

func TestDisabledRoutesDoNotRequireHTTPFacilities(t *testing.T) {
	if err := Register(nil, packageconfig.DefaultOptions()); err != nil {
		t.Fatalf("default headless package required a router: %v", err)
	}
}

func TestEnabledRoutesReportMissingNativeRouterOrDriver(t *testing.T) {
	options := packageconfig.DefaultOptions()
	options.RoutesEnabled = true
	var absent *frameworkroute.Route
	for _, example := range []struct {
		name   string
		router contractsroute.Router
	}{
		{name: "missing binding"},
		{name: "typed nil binding", router: absent},
		{name: "native provider without driver", router: &frameworkroute.Route{}},
	} {
		t.Run(example.name, func(t *testing.T) {
			err := Register(example.router, options)
			if err == nil || !strings.Contains(err.Error(), ".routes.enabled") || !strings.Contains(err.Error(), "HTTP driver") {
				t.Fatalf("missing HTTP facility did not produce an actionable configuration error: %v", err)
			}
		})
	}
}

// recorder is a minimal native Router double: the real Gin router runs in the
// workbench consumer; this pins the declared path, name and middleware order.
type recorder struct {
	contractsroute.Router
	prefix             string
	middleware         []http.Middleware
	path               string
	name               string
	handler            http.HandlerFunc
	postPath, postName string
	postHandler        http.HandlerFunc
}

func (r *recorder) Prefix(path string) contractsroute.Router { r.prefix = path; return r }
func (r *recorder) Middleware(values ...http.Middleware) contractsroute.Router {
	r.middleware = append(r.middleware, values...)
	return r
}
func (r *recorder) Group(handler contractsroute.GroupFunc) { handler(r) }
func (r *recorder) Get(path string, handler http.HandlerFunc) contractsroute.Action {
	r.path, r.handler = path, handler
	return action{r: r}
}

func (r *recorder) Post(path string, handler http.HandlerFunc) contractsroute.Action {
	r.postPath, r.postHandler = path, handler
	return action{r: r, post: true}
}

type action struct {
	r    *recorder
	post bool
}

func (a action) Name(name string) contractsroute.Action {
	if a.post {
		a.r.postName = name
	} else {
		a.r.name = name
	}
	return a
}
func (a action) WithoutMiddleware(...http.Middleware) contractsroute.Action {
	return a
}

type hostMiddleware struct{ http.Middleware }

func TestEnabledRouteRegistersGateBeforeHostMiddleware(t *testing.T) {
	options := packageconfig.DefaultOptions()
	options.RoutesEnabled = true
	options.RoutePrefix = "api/greetings"
	host := hostMiddleware{}
	options.RouteMiddleware = []http.Middleware{host}
	router := &recorder{}
	if err := Register(router, options); err != nil {
		t.Fatal(err)
	}
	if router.prefix != "api/greetings" || router.path != "/greet" || router.name != metadata.Name+".greet" || router.handler == nil {
		t.Fatalf("route declaration: %+v", router)
	}
	if len(router.middleware) != 2 {
		t.Fatalf("middleware: %#v", router.middleware)
	}
	if _, ok := router.middleware[0].(*packagemiddleware.EnsureEnabled); !ok || router.middleware[1] != host {
		t.Fatalf("enablement gate must run before host middleware: %#v", router.middleware)
	}
}

func TestEnabledRouteValidatesOptionsBeforeTouchingTheRouter(t *testing.T) {
	options := packageconfig.DefaultOptions()
	options.RoutesEnabled = true
	options.RoutePrefix = "../escape"
	router := &recorder{}
	if err := Register(router, options); err == nil || router.prefix != "" {
		t.Fatalf("invalid prefix registered: %v %+v", err, router)
	}
}

func TestEnabledRoutesRegisterJSONPostAlongsideGet(t *testing.T) {
	options := packageconfig.DefaultOptions()
	options.RoutesEnabled = true
	router := &recorder{}
	if err := Register(router, options); err != nil {
		t.Fatal(err)
	}
	if router.postPath != "/greet" || router.postName != metadata.Name+".greet.json" || router.postHandler == nil {
		t.Fatalf("JSON route=%+v", router)
	}
	if router.path != "/greet" || router.name != metadata.Name+".greet" {
		t.Fatal("GET route changed")
	}
}
