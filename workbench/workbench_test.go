package main_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/goravel/framework/support/color"

	skeleton "github.com/elcomware/goravel-package-skeleton"
	packagemigrations "github.com/elcomware/goravel-package-skeleton/database/migrations"
	"github.com/elcomware/goravel-package-skeleton/workbench/bootstrap"
)

// Goravel 1.18 owns a process-global application and driver facades. A fresh
// process per scenario exercises its real lifecycle without leaking a previous
// application's container, configuration, migrations or routes into the next.
func TestWorkbench(t *testing.T) {
	for _, scenario := range []string{"http_defaults", "http_override", "container_artisan", "migrations_disabled", "migrations_enabled"} {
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
			command := exec.CommandContext(ctx, executable, "-test.run=^TestWorkbenchProcess$", "-test.v")
			command.Env = environmentWith(overrides)
			output, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("native workbench scenario failed: %v\n%s", err, output)
			}
		})
	}
}

func TestWorkbenchProcess(t *testing.T) {
	scenario := os.Getenv("WORKBENCH_TEST_SCENARIO")
	if scenario == "" {
		t.Skip("executed by TestWorkbench in an isolated process")
	}
	app := bootstrap.Boot()
	t.Cleanup(func() {
		if err := app.Shutdown(); err != nil {
			t.Errorf("shutdown: %v", err)
		}
	})

	switch scenario {
	case "container_artisan":
		service, err := skeleton.Resolve(app)
		if err != nil {
			t.Fatalf("resolve the package registered by bootstrap.Providers: %v", err)
		}
		registered, err := app.Make(skeleton.Binding)
		if err != nil || registered != service {
			t.Fatalf("Resolve did not use the application's registered singleton: instance=%T, error=%v", registered, err)
		}
		if again, err := skeleton.Resolve(app); err != nil || again != service {
			t.Fatalf("provider binding is not a singleton: %v", err)
		}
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
