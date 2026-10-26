package main_test

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/goravel/framework/contracts/foundation"
	contractshttp "github.com/goravel/framework/contracts/http"
	frameworkfacades "github.com/goravel/framework/facades"
	"github.com/goravel/framework/support/color"

	packageapi "github.com/gorazana/package-skeleton"
	"github.com/gorazana/package-skeleton/contracts"
	packageactions "github.com/gorazana/package-skeleton/core/actions"
	packagequeries "github.com/gorazana/package-skeleton/core/queries"
	packagemigrations "github.com/gorazana/package-skeleton/database/migrations"
	packagefacades "github.com/gorazana/package-skeleton/facades"
	appfacades "github.com/gorazana/package-skeleton/workbench/app/facades"
	"github.com/gorazana/package-skeleton/workbench/app/models"
	"github.com/gorazana/package-skeleton/workbench/app/services"
	"github.com/gorazana/package-skeleton/workbench/bootstrap"
)

// Goravel 1.18 owns a process-global application and driver facades. A fresh
// process per scenario exercises its real lifecycle without leaking a previous
// application's container, configuration, migrations or routes into the next.
func TestWorkbench(t *testing.T) {
	for _, scenario := range []string{
		"http_defaults", "http_override", "container_artisan", "application_service", "facade_overrides",
		"package_routes", "package_routes_default", "package_routes_disabled", "package_routes_prefix",
		"package_routes_middleware", "package_routes_validation", "package_routes_json", "package_routes_disabled_service",
		"migrations_disabled", "migrations_enabled",
	} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			overrides := map[string]string{
				"WORKBENCH_TEST_SCENARIO": scenario,
				"WORKBENCH_MIGRATIONS":    "false",
				"APP_ENV":                 "testing",
				"APP_KEY":                 "12345678901234567890123456789012",
				"APP_DEBUG":               "false",
				"DB_DATABASE":             filepath.Join(dir, "test.sqlite"),
				"LOG_PATH":                filepath.Join(dir, "workbench.log"),
				"SKELETON_GREETING":       "Hello",
				"SKELETON_ENABLED":        "true",
				"SKELETON_ROUTES_ENABLED": "true",
				"SKELETON_ROUTE_PREFIX":   "skeleton",
			}
			if scenario == "http_override" {
				overrides["SKELETON_GREETING"] = "Bonjour"
			}
			if scenario == "container_artisan" {
				overrides["SKELETON_GREETING"] = "Workbench"
			}
			if scenario == "migrations_enabled" {
				overrides["WORKBENCH_MIGRATIONS"] = "true"
			}
			if scenario == "package_routes_disabled" {
				overrides["SKELETON_ROUTES_ENABLED"] = "false"
			}
			if scenario == "package_routes_prefix" {
				overrides["SKELETON_ROUTE_PREFIX"] = "example/api"
			}
			if scenario == "package_routes_disabled_service" {
				overrides["SKELETON_ENABLED"] = "false"
			}
			command := exec.CommandContext(ctx, executable, append([]string{"-test.run=^TestWorkbenchProcess$", "-test.v"}, childCoverage()...)...)
			command.Env = environmentWith(overrides)
			output, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("native workbench scenario failed: %v\n%s", err, output)
			}
		})
	}
}

// TestWorkbenchPostgreSQL runs the package migration, ORM action/query and
// rollback against a real PostgreSQL server. It is opt-in: without
// WORKBENCH_POSTGRES_HOST it is skipped and PostgreSQL is NOT verified.
// SQLite results are never presented as PostgreSQL verification.
func TestWorkbenchPostgreSQL(t *testing.T) {
	host := os.Getenv("WORKBENCH_POSTGRES_HOST")
	if host == "" {
		t.Skip("PostgreSQL not verified: set WORKBENCH_POSTGRES_HOST (and _PORT, _USER, _PASSWORD, _DATABASE) to an empty test database")
	}
	value := func(name, fallback string) string {
		if v := os.Getenv("WORKBENCH_POSTGRES_" + name); v != "" {
			return v
		}
		return fallback
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	command := exec.CommandContext(ctx, executable, "-test.run=^TestWorkbenchProcess$", "-test.v")
	command.Env = environmentWith(map[string]string{
		"WORKBENCH_TEST_SCENARIO": "migrations_enabled",
		"WORKBENCH_EXPECT_DRIVER": "postgres",
		"WORKBENCH_MIGRATIONS":    "true",
		"APP_ENV":                 "testing",
		"APP_KEY":                 "12345678901234567890123456789012",
		"APP_DEBUG":               "false",
		"DB_CONNECTION":           "postgres",
		"DB_HOST":                 host,
		"DB_PORT":                 value("PORT", "5432"),
		"DB_USERNAME":             value("USER", "postgres"),
		"DB_PASSWORD":             value("PASSWORD", ""),
		"DB_DATABASE":             value("DATABASE", "workbench"),
		"LOG_PATH":                filepath.Join(dir, "workbench.log"),
		"SKELETON_GREETING":       "Hello",
		"SKELETON_ENABLED":        "true",
		"SKELETON_ROUTES_ENABLED": "true",
		"SKELETON_ROUTE_PREFIX":   "skeleton",
	})
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("PostgreSQL workbench scenario failed: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "database server: PostgreSQL ") {
		t.Fatalf("scenario did not prove it ran on PostgreSQL:\n%s", output)
	}
}

// childCoverage forwards the coverage directory Go created for this test
// binary, so statements executed by the re-executed scenario processes are
// merged into the same workbench profile instead of being lost.
func childCoverage() []string {
	if directory := flag.Lookup("test.gocoverdir"); directory != nil && directory.Value.String() != "" {
		return []string{"-test.gocoverdir=" + directory.Value.String()}
	}
	return nil
}

func TestWorkbenchProcess(t *testing.T) {
	scenario := os.Getenv("WORKBENCH_TEST_SCENARIO")
	if scenario == "" {
		t.Skip("executed by TestWorkbench in an isolated process")
	}
	// Native configuration is prepared before boot; each scenario owns a fresh
	// process, so these host choices cannot leak into another application.
	switch scenario {
	case "package_routes_default":
		frameworkfacades.Config().Add("skeleton", map[string]any{"greeting": "Hello"})
	case "package_routes_middleware":
		frameworkfacades.Config().Add("skeleton", map[string]any{
			"routes": map[string]any{
				"enabled":    true,
				"middleware": []contractshttp.Middleware{requireWorkbenchAccess{}},
			},
		})
	case "package_routes_validation", "package_routes_json":
		frameworkfacades.Config().Add("skeleton", map[string]any{
			"max_name_length": 3,
			"default_name":    "Ada",
			"routes":          map[string]any{"enabled": true},
		})
	}
	app := bootstrap.Boot()
	t.Cleanup(func() {
		if err := app.Shutdown(); err != nil {
			t.Errorf("shutdown: %v", err)
		}
	})
	if driver := os.Getenv("WORKBENCH_EXPECT_DRIVER"); driver != "" {
		if got := app.MakeConfig().GetString("database.default"); got != driver {
			t.Fatalf("database.default = %q, want %q", got, driver)
		}
		var version string
		if err := app.MakeOrm().Query().Raw("SELECT version()").Scan(&version); err != nil {
			t.Fatalf("query the database server version: %v", err)
		}
		// Printed for the parent test, which checks the real server identity.
		t.Logf("database server: %s", version)
	}

	switch scenario {
	case "application_service":
		instance, err := app.Make(services.SkeletonBinding)
		if err != nil {
			t.Fatalf("resolve the application service registered by AppServiceProvider: %v", err)
		}
		service, ok := instance.(*services.SkeletonService)
		if !ok {
			t.Fatalf("application greeting binding = %T, want a greeting service", instance)
		}
		message, err := service.Greet("Ada")
		if err != nil || message != "Hello, Ada!" {
			t.Fatalf("application service greeting = %q, error=%v", message, err)
		}
		assertHTTPGreeting(t, app, "/skeleton?name=Ada", message)
		if app.MakeSchema().HasTable("skeleton_records") {
			t.Fatal("greeting application path unexpectedly required the optional table")
		}
	case "facade_overrides":
		original, err := packageapi.Resolve(app)
		if err != nil {
			t.Fatal(err)
		}
		assertFacadeBinding(t, app, original)
		instance, err := app.Make(services.SkeletonBinding)
		if err != nil {
			t.Fatal(err)
		}
		greetings := instance.(*services.SkeletonService)
		assertHTTPGreeting(t, app, "/skeleton?name=Ada", "Hello, Ada!")
		assertHTTPGreeting(t, app, "/skeleton/greet?name=Ada", "Hello, Ada!")

		host := &hostGreeting{prefix: "Host "}
		app.Instance(packageapi.Binding, host)
		app.Fresh(packageapi.Binding)
		assertFacadeBinding(t, app, host)
		if message, err := greetings.Greet("Ada"); err != nil || message != "Host Ada" {
			t.Fatalf("existing application service retained the package binding: message=%q, error=%v", message, err)
		}
		assertHTTPGreeting(t, app, "/skeleton?name=Ada", "Host Ada")
		assertHTTPGreeting(t, app, "/skeleton/greet?name=Ada", "Host Ada")

		// Re-register a provider with the host's factory and refresh the native
		// container. Existing application services and routes must see it too.
		(&packageapi.ServiceProvider{Factory: func(_ foundation.Application, options packageapi.Options) (contracts.Service, error) {
			options.Greeting = "Factory " + options.Greeting
			return packageapi.New(options)
		}}).Register(app)
		app.Fresh(packageapi.Binding)
		factoryService := packagefacades.Skeleton()
		if factoryService == original || factoryService == host {
			t.Fatal("provider factory returned a stale container instance")
		}
		assertFacadeBinding(t, app, factoryService)
		if message, err := greetings.Greet("Ada"); err != nil || message != "Factory Hello, Ada!" {
			t.Fatalf("application service did not use the configured provider factory: message=%q, error=%v", message, err)
		}
		assertHTTPGreeting(t, app, "/skeleton?name=Ada", "Factory Hello, Ada!")
		assertHTTPGreeting(t, app, "/skeleton/greet?name=Ada", "Factory Hello, Ada!")
	case "package_routes":
		assertPackageRouteState(t, app, "/skeleton/greet", true)
		assertHTTPGreeting(t, app, "/skeleton/greet?name=Ada", "Hello, Ada!")
		assertHTTPGreeting(t, app, "/skeleton/greet", "Hello, Goravel!")
		assertHTTPGreeting(t, app, "/skeleton?name=Ada", "Hello, Ada!")
	case "package_routes_default", "package_routes_disabled":
		assertPackageRouteState(t, app, "/skeleton/greet", false)
		assertHTTPGreeting(t, app, "/skeleton?name=Ada", "Hello, Ada!")
	case "package_routes_prefix":
		assertHTTPGreeting(t, app, "/example/api/greet?name=Ada", "Hello, Ada!")
		assertPackageRouteState(t, app, "/skeleton/greet", false)
		assertHTTPGreeting(t, app, "/skeleton?name=Ada", "Hello, Ada!")
	case "package_routes_middleware":
		assertHTTPStatus(t, app, "/skeleton/greet?name=Ada", http.StatusForbidden)
		request := httptest.NewRequest(http.MethodGet, "/skeleton/greet?name=Ada", nil)
		request.Header.Set("X-Workbench-Access", "allowed")
		recorder := httptest.NewRecorder()
		app.MakeRoute().ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK || recorder.Header().Get("X-Workbench-Middleware") != "applied" {
			t.Fatalf("configured middleware was not applied: status=%d, headers=%v, body=%s", recorder.Code, recorder.Header(), recorder.Body.String())
		}
		var body struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Message != "Hello, Ada!" {
			t.Fatalf("allowed package response: body=%s, error=%v", recorder.Body.String(), err)
		}
		// The package group must not impose its middleware on host routes.
		assertHTTPGreeting(t, app, "/skeleton?name=Ada", "Hello, Ada!")
	case "package_routes_validation":
		assertHTTPGreeting(t, app, "/skeleton/greet?name="+url.QueryEscape(" ééé "), "Hello, ééé!")
		assertHTTPGreeting(t, app, "/skeleton/greet", "Hello, Ada!")
		for _, path := range []string{
			"/skeleton/greet?name=" + url.QueryEscape("éééé"),
			"/skeleton/greet?name=Ada&name=Eve",
		} {
			recorder := assertHTTPStatus(t, app, path, http.StatusUnprocessableEntity)
			var body struct {
				Error  string                       `json:"error"`
				Fields map[string]map[string]string `json:"fields"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Error == "" || len(body.Fields["name"]) == 0 {
				t.Fatalf("expected native field validation errors: body=%s, error=%v", recorder.Body.String(), err)
			}
		}

	case "package_routes_json":
		for _, tc := range []struct {
			name, contentType, body, message string
			status                           int
		}{
			{name: "JSON body trimmed before validation", contentType: "application/json", body: `{"name":" ééé "}`, message: "Hello, ééé!", status: 200},
			{name: "JSON charset", contentType: "application/json; charset=utf-8", body: `{"name":"Ada"}`, message: "Hello, Ada!", status: 200},
			{name: "noncanonical JSON token", contentType: "Application/JSON", body: `{"name":"Zoe"}`, status: 415},
			{name: "optional name", contentType: "application/json", body: `{}`, message: "Hello, Ada!", status: 200},
			{name: "malformed JSON", contentType: "application/json", body: `{"name":`, status: 400},
			{name: "numeric name", contentType: "application/json", body: `{"name":42}`, status: 400},
			{name: "null name", contentType: "application/json", body: `{"name":null}`, status: 400},
			{name: "array name", contentType: "application/json", body: `{"name":["Ada"]}`, status: 400},
			{name: "over configured maximum", contentType: "application/json", body: `{"name":"éééé"}`, status: 422},
			{name: "form", contentType: "application/x-www-form-urlencoded", body: "name=Ada", status: 415},
			{name: "missing content type", body: `{"name":"Ada"}`, status: 415},
		} {
			t.Run(tc.name, func(t *testing.T) {
				request := httptest.NewRequest(http.MethodPost, "/skeleton/greet", strings.NewReader(tc.body))
				if tc.contentType != "" {
					request.Header.Set("Content-Type", tc.contentType)
				}
				recorder := httptest.NewRecorder()
				app.MakeRoute().ServeHTTP(recorder, request)
				if recorder.Code != tc.status {
					t.Fatalf("POST JSON status=%d want=%d body=%s", recorder.Code, tc.status, recorder.Body.String())
				}
				var body struct {
					Message string                       `json:"message"`
					Error   string                       `json:"error"`
					Fields  map[string]map[string]string `json:"fields"`
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if tc.status == 200 && body.Message != tc.message {
					t.Fatalf("JSON body was not bound: %s", recorder.Body.String())
				}
				if tc.status != 200 && body.Error == "" {
					t.Fatalf("missing JSON error: %s", recorder.Body.String())
				}
				if tc.status == 422 && len(body.Fields["name"]) == 0 {
					t.Fatalf("missing native field errors: %s", recorder.Body.String())
				}
			})
		}
	case "package_routes_disabled_service":
		recorder := assertHTTPStatus(t, app, "/skeleton/greet?name=Ada", http.StatusServiceUnavailable)
		var body struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Error == "" {
			t.Fatalf("disabled package response: body=%s, error=%v", recorder.Body.String(), err)
		}
	case "container_artisan":
		service, err := packageapi.Resolve(app)
		if err != nil {
			t.Fatalf("resolve the package registered by bootstrap.Providers: %v", err)
		}
		registered, err := app.Make(packageapi.Binding)
		if err != nil || registered != service {
			t.Fatalf("Resolve did not use the application's registered singleton: instance=%T, error=%v", registered, err)
		}
		if again, err := packageapi.Resolve(app); err != nil || again != service {
			t.Fatalf("provider binding is not a singleton: %v", err)
		}
		assertFacadeBinding(t, app, service)
		message, err := service.Greet("Ada")
		if err != nil || message != "Workbench, Ada!" {
			t.Fatalf("provider did not use the host configuration: message=%q, error=%v", message, err)
		}
		artisan := app.MakeArtisan()
		if artisan == nil {
			t.Fatal("native Artisan binding is unavailable")
		}
		var commandErr error
		output := color.CaptureOutput(func(_ io.Writer) {
			commandErr = artisan.Call("--no-ansi skeleton:greet Ada")
		})
		if commandErr != nil || strings.TrimSpace(output) != message {
			t.Fatalf("native package command did not use the registered service: output=%q, error=%v", output, commandErr)
		}
	case "http_defaults", "http_override":
		greeting := "Hello"
		if scenario == "http_override" {
			greeting = "Bonjour"
		}
		for _, example := range []struct{ path, message string }{
			{"/skeleton?name=Ada", greeting + ", Ada!"},
			{"/", greeting + ", Goravel!"},
		} {
			recorder := httptest.NewRecorder()
			app.MakeRoute().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, example.path, nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d: %s", example.path, recorder.Code, recorder.Body.String())
			}
			var body struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Message != example.message {
				t.Fatalf("GET %s message = %q, want %q", example.path, body.Message, example.message)
			}
		}
		tooLong := httptest.NewRecorder()
		app.MakeRoute().ServeHTTP(tooLong, httptest.NewRequest(http.MethodGet, "/skeleton?name="+strings.Repeat("x", 257), nil))
		if tooLong.Code != http.StatusUnprocessableEntity {
			t.Fatalf("oversized name status = %d, want 422", tooLong.Code)
		}
	case "migrations_disabled", "migrations_enabled", "published_migration":
		schema := app.MakeSchema()
		if schema == nil {
			t.Fatal("native SQLite schema binding is unavailable")
		}
		if schema.HasTable("skeleton_records") {
			t.Fatal("application boot unexpectedly executed the package migration")
		}
		if scenario == "published_migration" {
			count := 0
			for _, migration := range schema.Migrations() {
				if migration.Signature() == (&packagemigrations.CreateSkeletonRecords{}).Signature() {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("published migration signature registered %d times, want exactly once with the workbench opt-in enabled", count)
			}
		}
		if err := app.MakeArtisan().Call("migrate"); err != nil {
			t.Fatal(err)
		}
		if scenario == "migrations_disabled" {
			if schema.HasTable("skeleton_records") {
				t.Fatal("package migration ran without explicit opt-in")
			}
			return
		}
		if !schema.HasTable("skeleton_records") || !schema.HasColumn("skeleton_records", "name") {
			t.Fatal("native migrate did not create skeleton_records with its name column")
		}
		if scenario == "published_migration" && !schema.HasColumn("skeleton_records", "host_note") {
			t.Fatal("native migrate ignored the published host override: host_note column is missing")
		}
		if scenario == "migrations_enabled" {
			query := app.MakeOrm().WithContext(context.Background()).Query()
			create := packageactions.NewCreateRecord(query)
			record, err := create.Execute("  Ada  ")
			if err != nil {
				t.Fatalf("create the package model through its native ORM action: %v", err)
			}
			if record.ID == 0 || record.Name != "Ada" || record.CreatedAt == nil || record.UpdatedAt == nil {
				t.Fatalf("native ORM did not populate the model's id/timestamps: %+v", record)
			}
			var saved *models.SkeletonRecord
			saved, err = packagequeries.NewFindRecord(app.MakeOrm().Query()).Execute(record.ID)
			if err != nil {
				t.Fatalf("read the package model through its native ORM query: %v", err)
			}
			if saved.ID != record.ID || saved.Name != record.Name || saved.CreatedAt == nil || saved.UpdatedAt == nil {
				t.Fatalf("package model did not round trip through skeleton_records: saved=%+v, created=%+v", saved, record)
			}
			if _, err := create.Execute(" \t "); err == nil {
				t.Fatal("create action accepted an empty normalized name")
			}
			count, err := app.MakeOrm().Query().Model(&models.SkeletonRecord{}).Count()
			if err != nil || count != 1 {
				t.Fatalf("invalid create changed stored records: count=%d, error=%v", count, err)
			}
			if missing, err := packagequeries.NewFindRecord(app.MakeOrm().Query()).Execute(record.ID + 1); err == nil || missing != nil {
				t.Fatalf("missing record did not preserve the native query error: record=%+v, error=%v", missing, err)
			}
		}
		if err := app.MakeArtisan().Call("migrate:rollback"); err != nil {
			t.Fatal(err)
		}
		if schema.HasTable("skeleton_records") {
			t.Fatal("native migrate:rollback did not remove skeleton_records")
		}
	default:
		t.Fatalf("unknown workbench scenario %q", scenario)
	}
}

type hostGreeting struct{ prefix string }

func (service *hostGreeting) Greet(name string) (string, error) {
	return service.prefix + name, nil
}

// This host-owned middleware proves the package accepts native middleware
// objects and scopes them to its own route group.
type requireWorkbenchAccess struct{}

func (requireWorkbenchAccess) Signature() string { return "workbench.require_access" }

func (requireWorkbenchAccess) Handle(ctx contractshttp.Context) {
	if ctx.Request().Header("X-Workbench-Access") != "allowed" {
		_ = ctx.Response().Json(http.StatusForbidden, map[string]string{"error": "Workbench access required"}).Abort()
		return
	}
	ctx.Response().Header("X-Workbench-Middleware", "applied")
	ctx.Request().Next()
}

func assertFacadeBinding(t *testing.T, app foundation.Application, expected contracts.Service) {
	t.Helper()
	resolved, err := packageapi.Resolve(app)
	if err != nil || resolved != expected {
		t.Fatalf("explicit resolver binding = %T, want %T; error=%v", resolved, expected, err)
	}
	if packagefacades.Skeleton() != expected || appfacades.Skeleton() != expected {
		t.Fatal("package facade and application facade do not share the current container binding")
	}
}

func assertHTTPGreeting(t *testing.T, app foundation.Application, path, expected string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	app.MakeRoute().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d: %s", path, recorder.Code, recorder.Body.String())
	}
	var body struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Message != expected {
		t.Fatalf("GET %s message = %q, want %q", path, body.Message, expected)
	}
}

func assertHTTPStatus(t *testing.T, app foundation.Application, path string, expected int) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	app.MakeRoute().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	if recorder.Code != expected {
		t.Fatalf("GET %s status = %d, want %d: %s", path, recorder.Code, expected, recorder.Body.String())
	}
	return recorder
}

func assertPackageRouteState(t *testing.T, app foundation.Application, path string, expected bool) {
	t.Helper()
	found := false
	for _, route := range app.MakeRoute().GetRoutes() {
		if route.Path != path {
			continue
		}
		// Native Gin records a GET route as GET|HEAD in its route inventory.
		for _, method := range strings.Split(route.Method, "|") {
			if method == http.MethodGet {
				found = true
				break
			}
		}
	}
	if found != expected {
		t.Fatalf("package GET route %s registered=%t, want %t", path, found, expected)
	}
}

func environmentWith(overrides map[string]string) []string {
	environment := make([]string, 0, len(os.Environ())+len(overrides))
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if _, replaced := overrides[key]; !replaced {
			environment = append(environment, entry)
		}
	}
	for key, value := range overrides {
		environment = append(environment, key+"="+value)
	}
	return environment
}
