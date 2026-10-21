# Testing the package and its consumers

## Commands

```sh
make verify
```

This runs formatting validation, vet, root race tests, native host integration and workbench race tests. The workbench is a nested module: a root `go test ./...` alone does not test it.

Useful individual checks:

```sh
go test -race -count=1 ./...
go test -tags=integration -count=1 ./tests/integration
go vet ./...
cd workbench
go test -race -count=1 ./...
go vet ./...
```

## What each layer proves

Root service/configuration tests exercise real default/override behavior, service disablement, Unicode length validation and malformed template errors. Resource tests operate on real temporary files and verify per-file precedence and traversal confinement.

Provider boundary tests use a narrow adapter to verify the package's registration callback and replacement contract. They are unit tests, not proof that a complete application booted.

Installation tests run Goravel's actual source modification helpers against temporary canonical modern/legacy host fixtures. Native host acceptance builds a separate consuming Go module and invokes the actual setup entry point, compiled host, Artisan publishing and custom provider replacement. It also boots a compiled application outside its source tree, proving that ordinary runtime use does not depend on a go.mod file.

The workbench tests exercise real HTTP and SQLite behavior. A copied workbench also publishes a migration through native Artisan, adds an application-only column, and proves that the published source runs exactly once and can roll back. Goravel's `foundation.NewApplication()` returns the framework's process-global app, and even container factories use that global. Full host cases therefore run in fresh processes rather than treating repeated constructors as isolation.

### Template authoring checks

These checks belong to the upstream skeleton. Initialization removes the
configurator and its generation tests from the resulting package, which retains
its runtime, installation, integration and workbench tests.

Generator tests validate metadata, manifest boundaries, safe destination creation and generated module identity. The generated package and its workbench must also compile and pass their tests; a green template does not prove renamed imports work.

The authoring CLI tests exercise interactive defaults, editable answers, cancellation,
end-of-input handling and scripted JSON output. In-place initialization also needs
coverage for its cleanup plan, preservation of unrelated files and Git metadata,
destination conflicts, dry runs and recovery after a failed write. Native generated
acceptance covers both in-place initialization and separate-directory generation.

### Workbench setup checks

The retained workbench command has separate tests for dependency/build failures, environment
creation, missing-key initialization and repeat setup without replacing existing
settings. These command tests complement the native HTTP and SQLite integration
tests; they do not replace a real application boot.

## Environment limits

Tests may download pinned Go modules on a cold cache. Go is required for source publication and compilation checks. Race testing needs a supported compiler/platform. SQLite workbench results do not establish PostgreSQL, MySQL or another production driver's behavior. Inertia/browser/SSR integration is an optional separate surface, not covered by the core greeting workbench.

CI defines supported compatibility lanes. A configured lane is not evidence it passed; inspect its actual run. Release claims should link the completed run and identify the exact commit.
