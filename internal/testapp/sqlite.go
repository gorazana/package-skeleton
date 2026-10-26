// Package testapp boots real Goravel applications for package tests. Import it
// only from tests; its SQLite driver never belongs in a consumer's runtime.
package testapp

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/goravel/framework/contracts/database/driver"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/database"
	databasedriver "github.com/goravel/framework/database/driver"
	"github.com/goravel/framework/facades"
	frameworkfoundation "github.com/goravel/framework/foundation"
	"github.com/goravel/framework/log"
	"github.com/goravel/framework/support"
	"github.com/goravel/sqlite"
	sqlitefacades "github.com/goravel/sqlite/facades"
)

const childEnvironment = "GORAZANA_TESTAPP_CHILD"

// Run executes scenario with a real Goravel application and a fresh SQLite
// file under t.TempDir. Each invocation boots in a separate test process because
// Goravel's application, facades and driver cache are process globals. Call Run
// once per test or subtest, before calling t.Parallel. The callback can register
// its own schema, providers or fault injection without affecting another boot.
// A test timeout also bounds the child process. Coverage counters are forwarded
// to the parent Go test coverage directory, including -coverpkg instrumentation.
func Run(t *testing.T, scenario func(*testing.T, foundation.Application)) {
	t.Helper()
	if os.Getenv(childEnvironment) == t.Name() {
		scenario(t, bootSQLite(t))
		return
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	args := []string{"-test.run=^" + regexp.QuoteMeta(t.Name()) + "$", "-test.count=1", "-test.v"}
	if directory := flag.Lookup("test.gocoverdir"); directory != nil && directory.Value.String() != "" {
		args = append(args, "-test.gocoverdir="+directory.Value.String())
	}
	command := exec.CommandContext(ctx, executable, args...)
	for _, item := range os.Environ() {
		if !strings.HasPrefix(item, childEnvironment+"=") {
			command.Env = append(command.Env, item)
		}
	}
	command.Env = append(command.Env, childEnvironment+"="+t.Name())
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("isolated Goravel/SQLite scenario: %v\n%s", err, output)
	}
}

func bootSQLite(t *testing.T) foundation.Application {
	t.Helper()
	directory := t.TempDir()
	t.Chdir(directory)
	support.RootPath = directory
	app := frameworkfoundation.Setup().WithConfig(func() {
		config := facades.Config()
		config.Add("app", map[string]any{
			"name": "Package test", "env": "testing", "debug": false,
			"key": "01234567890123456789012345678901", "timezone": "UTC",
			"locale": "en", "fallback_locale": "en",
		})
		config.Add("logging", map[string]any{
			"default": "single", "channels": map[string]any{"single": map[string]any{
				"driver": "single", "path": filepath.Join(directory, "test.log"),
				"level": "debug", "print": false, "formatter": "text",
			}},
		})
		config.Add("database", map[string]any{
			"default": "sqlite",
			"connections": map[string]any{"sqlite": map[string]any{
				"database": filepath.Join(directory, "test.sqlite"),
				// SQLite serializes writes; busy_timeout also covers separate connections.
				"dsn":    "file:" + filepath.ToSlash(filepath.Join(directory, "test.sqlite")) + "?_pragma=busy_timeout(5000)",
				"prefix": "", "singular": false,
				"via": func() (driver.Driver, error) { return sqlitefacades.Sqlite("sqlite") },
			}},
			"pool":           map[string]any{"max_idle_conns": 4, "max_open_conns": 4},
			"slow_threshold": 200, "migrations": map[string]any{"table": "migrations"},
		})
	}).WithProviders(func() []foundation.ServiceProvider {
		return []foundation.ServiceProvider{&log.ServiceProvider{}, &database.ServiceProvider{}, &sqlite.ServiceProvider{}}
	}).Create()
	t.Cleanup(func() {
		if err := app.Shutdown(); err != nil {
			t.Errorf("shutdown test application: %v", err)
		}
		databasedriver.CloseConnections()
	})
	if app.MakeOrm() == nil || app.MakeSchema() == nil {
		t.Fatal("test database facades did not boot")
	}
	return app
}
