# Goravel workbench

A Goravel 1.18 application for developing the package in the parent directory. It uses the real framework, the official Gin HTTP driver, and SQLite. Its local module replacement points to `..`, so package changes are used on the next build.

## Start the application

From the package root:

```sh
go run -C workbench ./cmd/workbench serve
```

Or, from this directory:

```sh
go run ./cmd/workbench serve
```

The command prepares both application modules and the pinned Air development tool, creates `.env` when needed, generates a missing application key, and starts Goravel with live reload. Existing settings and keys are retained. `setup` prepares the application without starting it; `install` is an alias. Make users can run `make -C workbench serve` from the package root.

Open [http://127.0.0.1:3000/skeleton?name=Ada](http://127.0.0.1:3000/skeleton?name=Ada) for `{"message":"Hello, Ada!"}`. The root route uses the default name, `Goravel`. Stop with Ctrl-C. Set `APP_HOST` and `APP_PORT` in `.env` to change the listener. Terminal colors respect `NO_COLOR`.

## Live reload

Save a change in the parent package or this application. Air rebuilds and restarts Goravel automatically; wait for the terminal to show the app is running, then refresh your browser. Go source, module files, `.env`, configuration, native views, and stubs are watched. Build output, logs, databases, dependencies, and test files do not trigger rebuilds.

If compilation fails, the error stays visible in the terminal and the old server stops. Fix the code and save again; the watcher will recover. Environment preparation and key generation run once when `serve` starts, so rebuilds retain your settings and application key.

All reload settings live in `.air.toml`. Air is pinned in `tools/go.mod`, built using your current Go toolchain, and run without a global installation. Edit the watched paths or build command there and restart `serve` to load new watcher settings. For filesystems that do not deliver change events reliably, set `poll = true` and `poll_interval = 500` under `[build]`.

Use `go run ./cmd/workbench serve --no-watch` to build and run once. Air rebuilds the Go server; browser auto-refresh and frontend HMR are separate options. Packages using Vite, Inertia, or templ should run their chosen frontend/compiler watcher as described in [Frontend integration](../docs/FRONTEND.md).

## Application structure

Paths below are relative to `workbench/`.

| Location | Role |
| --- | --- |
| `main.go`, `bootstrap/app.go` | Boot the native application and its runners |
| `bootstrap/providers.go` | Register framework, driver, package, and application providers |
| `app/providers/app_service_provider.go` | Bind the application's greeting service |
| `app/http/controllers/skeleton_controller.go` | Receive the application service and handle HTTP input/output |
| `app/services/skeleton_service.go` | Use the package from an application service |
| `app/facades/skeleton.go` | Expose the package facade through the application's facade namespace |
| `app/models/skeleton_record.go` | Application alias for the package-owned ORM model |
| `routes/web.go` | Connect routes to the controller |
| `config/` | Native application configuration and a package override |
| `database/`, `bootstrap/migrations.go` | SQLite data and migration registration |
| `cmd/workbench/` | Environment setup and development server command |
| `.air.toml`, `tools/` | Reload settings and isolated, pinned development-tool dependencies |
| `ci/verify.sh`, `Makefile`, `*_test.go` | Application verification and development tasks |

A request follows the route, controller, `SkeletonService`, application facade, and package facade into Goravel's container. To use the package elsewhere in this application:

```go
import "github.com/gorazana/package-skeleton/workbench/app/facades"

message, err := facades.Skeleton().Greet("Ada")
```

The package also registers `GET /skeleton/greet` through its own `core/http` and `routes/` code. This workbench explicitly enables that optional route; consuming applications opt in through package configuration.

The facade uses the implementation selected by the application container; it does not keep a separate service cache. The application's provider is the place for additional bindings and package replacements.

## Try configuration and publication

`config/skeleton.go` overrides the greeting and enables the package example route while the package supplies missing defaults. Change its values or set `SKELETON_GREETING` in `.env`; `serve` rebuilds automatically. The same setting is used by HTTP and the package's Artisan command.

After setup, run native Artisan commands **inside `workbench/`**:

```sh
go run . artisan skeleton:greet Ada
go run . artisan skeleton:publish --tag=stubs
```

Edit `stubs/skeleton/skeleton.stub` to change the message. The published stub takes precedence on the next request; absent files fall back to the package's embedded defaults. The workbench already has a package config file, so config publication preserves it unless `--force` is requested. [Publishing](../docs/PUBLISHING.md) covers config, provider, and migration publication.

## Use the model and migration

From the package root, opt into and run the example migration:

```sh
make -C workbench migrate
```

This creates `skeleton_records` in the local SQLite database. The package model embeds Goravel's `orm.Model` and explicitly selects that table. The application exposes it through its own `app/models` namespace:

```go
import (
    "github.com/goravel/framework/facades"
    "github.com/gorazana/package-skeleton/workbench/app/models"
)

record := models.SkeletonRecord{Name: "Ada"}
err := facades.Orm().Query().Create(&record)
```

`make -C workbench rollback` rolls back the example. Without Make, set `WORKBENCH_MIGRATIONS=true` in the workbench environment and run `go run . artisan migrate` or `go run . artisan migrate:rollback` from this directory. The optional bundled migration is registered only when that setting is true; a published application migration takes precedence. Setup and publishing do not execute migrations.

## Verify the application

From the package root:

```sh
make -C workbench verify
```

Or run `bash workbench/ci/verify.sh`. This checks formatting, vet, race tests, native application behavior, and unchanged module files after tidy. The script works from any caller directory and is also used by GitHub Actions.

Tests exercise real HTTP, package routes and middleware, application services and facades, container replacements, native Artisan, package action/query/model persistence in SQLite, migrations and rollback, and a modified published migration.

To run the same migration, ORM and rollback scenario on PostgreSQL, point the opt-in test at an empty UTF-8 database (the official `postgres:16` image works as is):

```sh
WORKBENCH_POSTGRES_HOST=127.0.0.1 WORKBENCH_POSTGRES_PORT=5432 \
WORKBENCH_POSTGRES_USER=postgres WORKBENCH_POSTGRES_PASSWORD=secret WORKBENCH_POSTGRES_DATABASE=workbench \
go test -count=1 -run '^TestWorkbenchPostgreSQL$' -v .
```

Without those variables the test is skipped and reports that PostgreSQL was not verified. To develop against PostgreSQL, set `DB_CONNECTION=postgres` and the `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME` and `DB_PASSWORD` values in `.env`. Full application scenarios run in separate processes because Goravel's framework facades maintain application state. The helper's tests cover setup, environment preservation, cancellation, and real Air rebuilds across both modules, including compile-error recovery and listener shutdown.

The workbench is a separate Go module: package-root `go test ./...` does not include it. All workbench tooling and verification logic stays in this directory; the repository's `.github/workflows` file calls its CI script.

[Package architecture](../docs/ARCHITECTURE.md) · [Package README](../README.md) · [Configuration](../docs/CONFIGURATION.md) · [Testing](../docs/TESTING.md)
