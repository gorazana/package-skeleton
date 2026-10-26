# Testing the package and its consumers

## Commands

```sh
make verify
make -C workbench verify
```

The first command checks package formatting, vet, race tests, and native installation/publishing integration. The second runs the workbench's own `ci/verify.sh`: formatting, vet, race/native tests, and unchanged module files after tidy. These shortcuts use Make and Bash (including Git Bash on Windows). Race tests require a supported C toolchain.

The workbench is a nested module: root `go test ./...` does not include it. GitHub Actions keeps its required entry point in `.github/workflows/ci.yml` and delegates application verification to `workbench/ci/verify.sh`.

Useful individual checks:

```sh
go test -race -count=1 ./...
go test -tags=integration -count=1 ./tests/e2e
go vet ./...
cd workbench
go test -race -count=1 ./...
go vet ./...
```

## What each layer proves

`tests/unit` service/configuration tests exercise real default/override behavior, service disablement, Unicode length validation and malformed template errors. Resource tests operate on real temporary files and verify per-file precedence and traversal confinement.

Provider boundary tests use a narrow adapter to verify the package's registration callback and replacement contract. They are unit tests, not proof that a complete application booted.

Installation tests run Goravel's actual source modification helpers against temporary canonical modern/legacy host fixtures. `tests/e2e` native host acceptance builds a separate consuming Go module and invokes the actual setup entry point, compiled host, Artisan publishing and custom provider replacement. It also boots a compiled application outside its source tree, proving that ordinary runtime use does not depend on a go.mod file.

`tests/unit` also retains a distribution dependency guard in generated packages.
It checks root Go tool directives, direct requirements, the full selected module
graph, and package/setup import closures so workbench modules and Air's development
tools cannot silently become package dependencies. This check allows the
framework's own installation/publication dependencies and inherited tools; see
[the distribution boundary](RELEASING.md#what-a-consuming-application-receives).

`tests/feature` facade tests use the native Goravel container, including application binding replacement, factory overrides, and resolution failures. The workbench tests exercise real HTTP through an application service and `app/facades` wrapper, optional package routes with requests/middleware, and an ORM action/query/model create/read cycle in SQLite. A copied workbench also publishes a migration through native Artisan, adds an application-only column, and proves that the published source runs exactly once and can roll back. Goravel's `foundation.NewApplication()` returns the framework's process-global app, and even container factories use that global. Full host cases therefore run in fresh processes rather than treating repeated constructors as isolation.

### Template authoring checks

These checks belong to the upstream skeleton. Initialization removes the
configurator and its generation tests from the resulting package, which retains
its runtime, installation, integration and workbench tests.

Generator tests validate metadata, manifest boundaries, safe destination creation, generated module identity, and import-alias collisions. Three generated packages, including identifiers that differ only by underscores, must coexist with the application's own provider in Goravel's native provider repository. The same check compiles their published providers together in the host's namespace. The generated package and its workbench must also compile and pass their tests; a green template does not prove renamed imports work.

`TestGeneratedModuleDistributionAndNativeInstall` creates an official Go module
ZIP from a renamed package, exposes it through a temporary file-based module
proxy, and runs Goravel's actual `package:install` command from an independent
host with a fresh module cache and no `replace`. It checks the downloaded ZIP,
provider registration, selected dependency graph, import closure and binary
build information, then runs the installed command outside the source tree. Its
before/after module graph report distinguishes package additions from dependencies
already inherited from Goravel. This test belongs to the upstream generator;
`TestDistributionExcludesDevelopmentModules` survives initialization for ongoing
package maintenance.

The authoring CLI tests exercise owner/repository prompts, derived identifiers, partial flags, short confirmation choices, editable answers, cancellation,
end-of-input handling and scripted JSON output. In-place initialization also needs
coverage for its cleanup plan, preservation of unrelated files and Git metadata,
destination conflicts, dry runs and recovery after a failed write. Native generated
acceptance covers both in-place initialization and separate-directory generation.

### Workbench setup checks

The retained `workbench/cmd/workbench` command has separate tests for dependency/build failures, environment
creation, missing-key initialization and repeat setup without replacing existing
settings. Its live-reload regression runs the actual Air executable against an HTTP
application in two local Go modules. It edits package code, application code, `.env`,
and a view; verifies compile-error recovery and runtime-output exclusions; and checks
that cancellation releases the listener. These tests complement the native Goravel
HTTP and SQLite integration tests.

The workbench CI script also downloads and checks the isolated `workbench/tools`
module. Keep that module's go.mod and go.sum tidy when updating development tools.

## Environment limits

Database-enabled packages also include `internal/testapp` for real SQLite tests in the root module. Its isolated subprocesses forward coverage, so transaction and concurrent-writer tests count toward the root gate. See `core/actions/store_sqlite_test.go`. Provider doubles can use `internal/testsupport.NewApplication()` for a fully initialized native container.

Tests may download pinned Go modules on a cold cache. Go is required for source publication and compilation checks. Race testing needs a supported compiler/platform. SQLite workbench results do not establish PostgreSQL, MySQL or another production driver's behavior. Inertia/browser/SSR integration is an optional separate surface, not covered by the core greeting workbench.

The optional hosted workflow defines compatibility lanes. Private repositories opt in with `ENABLE_HOSTED_CI=true`. A configured or skipped lane is not evidence it passed; inspect its actual run. Release claims should identify the exact commit and link successful hosted results or retained local verification logs, stating which toolchains and platforms actually ran. See [Releasing](RELEASING.md#verify-without-hosted-actions).

## Frontend and browser tests

The base package has no frontend dependency or browser test runner. When a package gains a UI, keep its frontend unit/component tests with `resources/frontend/` and its consuming-app browser tests under `workbench/tests/browser/`. Build the actual production frontend and run it through the workbench; test routes, validation, published overrides, assets, and navigation. [Frontend integration](FRONTEND.md) explains the native view, templ, and Inertia boundaries. A passing Go suite alone does not validate those optional frontend paths.

For generated HTML/Markdown/JSON coverage and regression gates, see [Testing and Coverage](TESTING_AND_COVERAGE.md).
