# {{REPOSITORY}}

{{DESCRIPTION}}

[![License: MIT](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)
[![Go: 1.25+](https://img.shields.io/badge/Go-1.25%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![Goravel: 1.18](https://img.shields.io/badge/Goravel-1.18-6366F1?style=flat-square)](go.mod)
[![CI: workflows included](https://img.shields.io/badge/CI-workflows%20included-64748B?style=flat-square)](.github/workflows/ci.yml)

**Module:** `{{MODULE}}` · **Go package:** `{{PACKAGE}}` · **Maintainer:** {{AUTHOR}}

A native Goravel package with a service provider, facade, Artisan commands, configurable defaults, and publishable resources. Requires Go 1.25+; developed against Goravel 1.18.

## Start building your package

Your domain files use `{{PACKAGE}}`: `contracts/{{PACKAGE}}_service.go`, `core/services/{{PACKAGE}}_service.go`, and `core/providers/{{PACKAGE}}_service_provider.go`. The root `{{PACKAGE}}_service_provider.go` is the installation entry; `package.go` exposes `New`, `DefaultOptions`, and `Resolve`. Selected HTTP and database examples follow the same naming.

Replace the greeting operation with your domain behavior using the existing contract, validated configuration, and provider/facade wiring. [Building your first feature](docs/EXTENDING.md#start-with-the-files-already-generated) gives the edit points and consumer setup path. Exact selections and publication policy are recorded in `package.gorazana.json`.

## Check tests and coverage

```sh
go mod download            # install dependencies (once)
make test-fast             # quick check while you work
make test                  # every test, with the race detector
make integration           # install into a real, temporary Goravel app and use it
make -C workbench verify   # the workbench app: HTTP, database, live reload
make verify                # everything CI runs; ends with "Package verification passed."
go test -count=1 -run '^TestName$' -v ./core/services   # one test
```

Each package prints `ok` or `FAIL`, and any failure makes the command exit with an error.

**Coverage:**

```sh
make coverage              # then open coverage/index.html: red lines never ran
make coverage-all          # package and workbench, measured separately
```

The last lines of `make coverage` print the percentage and the gate result:
- `PASS`: coverage is at or above your baseline.
- `FAIL`: it dropped below the baseline.
- `NOT RUN`: no baseline is recorded yet, so nothing was checked.

`coverage/report.md` lists coverage per package, files with zero coverage, and functions below 80%.

This package starts **without** a baseline. When you are happy with the tests, record one and commit it:

```sh
make coverage-baseline && git add .coverage-baseline.json && git commit -m "Record coverage baseline"
```

See [testing and coverage](docs/TESTING_AND_COVERAGE.md) for every test layer, the reports, pull-request evidence and releases.

## Develop locally

From this package's root:

```sh
go run -C workbench ./cmd/workbench serve
```

The command prepares dependencies, the environment and application key, and starts Goravel with Air live reload. Existing settings are preserved. Open [http://127.0.0.1:3000/skeleton?name=Ada](http://127.0.0.1:3000/skeleton?name=Ada) for `{"message":"Hello, Ada!"}`. Save package or workbench changes, wait for the rebuild, then refresh the browser. Air is prepared automatically. Stop with Ctrl-C. Use `setup` to prepare without starting, or `serve --no-watch` to build and run once.

The workbench already uses this package through a local module replacement. It also enables the package-owned `/skeleton/greet` endpoint; other consuming applications opt into package routes through `skeleton.routes.enabled`. Its route, controller, application service, facade wrapper, and ORM model are working examples. See [the workbench guide](workbench/README.md).

## Install in a Goravel application

Once this module is available in its repository, run from the consuming application's root:

```sh
go run . artisan package:install {{MODULE}}@main
```

Use a release tag in place of `main` when distributing a versioned package. Native setup registers `skeleton.ServiceProvider`; see [installation details](docs/PUBLISHING.md) for supported application layouts.

The workbench and Air tooling are separate nested modules and are excluded from
this package's Go module archive. Installation adds the package and its dependency
graph to the application; it does not copy or run the workbench. Package docs and
tests remain in the downloaded source archive. [Distribution details](docs/RELEASING.md#what-a-consuming-application-receives)
explain source files, framework dependencies, and the compiled application.

## Use the facade

After application boot:

```go
import "{{MODULE}}/facades"

message, err := facades.Skeleton().Greet("Ada")
```

The facade resolves `contracts.Service` through Goravel's current container. An application can wrap it in `app/facades`, as the workbench does, or replace the binding through its provider. Use `skeleton.Resolve(app)` when you want to handle a resolution error explicitly; `skeleton.New(skeleton.DefaultOptions())` creates a separately configured instance. See [configuration](docs/CONFIGURATION.md).

The package also registers native Artisan commands:

```sh
go run . artisan skeleton:greet Ada
```

## Publish application overrides

Run these from a consuming Goravel app, including `workbench/`:

```sh
go run . artisan skeleton:publish --tag=config
go run . artisan skeleton:publish --tag=provider
go run . artisan skeleton:publish --tag=stubs
```

| Resource | Application behavior |
| --- | --- |
| `config/skeleton.go` | Published values override individual package defaults. |
| `app/providers/skeleton_service_provider.go` | The application-owned `{{PROVIDER}}` replaces the bundled provider registration. |
| `stubs/skeleton/` | Published files take precedence; missing files use bundled defaults. |
| Migration (`--tag=migrations`) | Registers the application copy; database changes run through the application's normal migration command. |

Existing files are preserved unless `--force` is requested. Rebuild after changing Go configuration, providers, or migrations. Stubs are read on each call. Bundled example migration registration is **{{MIGRATIONS}}** by default; explicit migration publication opts into registration. [Publishing](docs/PUBLISHING.md) covers all tags, migration selection, and uninstall behavior.

## Structure and tests

Package features live in `core/`; application code stays in `workbench/app/` or the consuming application's `app/`. The root contains a small public API and native provider entry. [Architecture](docs/ARCHITECTURE.md) maps each component to its directory and registration point.

| Location | Responsibility |
| --- | --- |
| `core/services/`, `config/`, `contracts/` | Package behavior and public contract |
| `core/providers/`, `facades/`, `core/console/commands/` | Goravel integration |
| `core/models/`, `core/actions/`, `core/queries/` | Persistence and use cases |
| `core/http/`, `routes/` | Controllers, requests, responses, middleware, and optional package routes |
| `database/`, `resources/`, `setup/`, `internal/` | Migrations, publication, installation, and private implementation |
| `tests/unit/`, `tests/feature/`, `tests/e2e/` | Package behavior, native integration, and installation/publishing acceptance |
| `workbench/` | Consuming application, development tooling, tests, and CI script |

Verify each module from the package root:

```sh
make verify
make -C workbench verify
```

[Testing](docs/TESTING.md) includes direct Go commands. These checks run locally without GitHub Actions. Keep application examples and their tooling in `workbench/`; the optional hosted workflow delegates workbench checks there. Private repositories opt in with `ENABLE_HOSTED_CI=true`.

## Guides

- [Architecture and registration](docs/ARCHITECTURE.md)
- [Extend the package](docs/EXTENDING.md)
- [Frontend integration](docs/FRONTEND.md)
- [Configuration](docs/CONFIGURATION.md) · [Publishing](docs/PUBLISHING.md)
- [Workbench](workbench/README.md) · [Testing](docs/TESTING.md)
- [Contributing](CONTRIBUTING.md) · [Releasing](docs/RELEASING.md)

[MIT license](LICENSE).

## Tests and coverage

Run `make verify` for native Go tests and `make coverage` to generate `coverage/index.html`, `coverage/report.md`, and `coverage/report.json`. Run `make coverage-baseline` after reviewing the actual results, and commit `.coverage-baseline.json` to enforce a package-specific coverage minimum. See [Testing and Coverage](docs/TESTING_AND_COVERAGE.md).
