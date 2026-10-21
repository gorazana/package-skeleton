# Native Goravel workbench

This directory is a runnable **Goravel 1.18 application** for developing the package in the parent directory. It boots the real framework container and providers, serves HTTP with the official Gin driver, exposes native Artisan commands, and uses the official SQLite adapter for migration experiments. It follows Goravel's application layout with a sample controller, routes, bootstrap, configuration and database directories.

The workbench is a separate Go module. Its `go.mod` uses a `replace` directive pointing the parent package's module to `..`, so package edits are used on the next build without publishing a version. Framework, Gin, and SQLite are pinned to `v1.18.0`. Use Go 1.25.0 or later; see [testing and compatibility](../docs/TESTING.md) for verification details. No Node installation or external database server is required.

The setup and serve commands work in a normal terminal on Linux, macOS or Windows. Advanced examples with inline environment variables use a Bash-compatible shell, such as Bash, Git Bash or WSL.

## Run it

Start **from the package root**, the directory containing `workbench`:

```sh
go run ./cmd/workbench serve
```

This single command prepares the root and workbench dependencies, creates `workbench/.env` if needed, generates a missing application key and starts the native Goravel application from its directory. Existing settings and nonempty keys are preserved. If you are already inside `workbench`, return to the package root with `cd ..` first.

To prepare the application without starting the server, run `go run ./cmd/workbench setup` from the package root. `install` is an alias for `setup`.

With the server running, open `http://127.0.0.1:3000/skeleton?name=Ada` in your browser, or use a second terminal:

```sh
curl 'http://127.0.0.1:3000/skeleton?name=Ada'
# {"message":"Hello, Ada!"}

curl 'http://127.0.0.1:3000/'
# {"message":"Hello, Goravel!"}
```

Stop the server with Ctrl-C. Your terminal stays in the package root. `APP_HOST` defaults to loopback and `APP_PORT` defaults to `3000`; change them in `workbench/.env` as needed. The setup and serve commands use color when a terminal supports it; set `NO_COLOR=1` to disable color.

If Make is available, `make workbench-setup` and `make workbench-serve` provide shortcuts from the package root. Inside `workbench`, `make setup` and `make serve` delegate to the same command. The example environment file contains no application key or other secrets.

## Change the package and see the result

Edit the package source, stop the server, then run `go run ./cmd/workbench serve` from the package root again. This workbench rebuilds the native application; it does not add a file watcher.

`workbench/config/skeleton.go` intentionally overrides only `skeleton.greeting`. The package supplies defaults for absent keys, including `default_name`, the 256-character name limit, and the `skeleton:*` command prefix. For an optional Artisan example after setup, switch to the application directory:

```sh
cd workbench
SKELETON_GREETING=Bonjour go run . artisan skeleton:greet Ada
# Bonjour, Ada!
```

You can add other package settings to the map in `config/skeleton.go`. For example, setting `"enabled": false` makes the HTTP example return status `503`; names over the configured length return `422`. Empty names use the package's `default_name`.

`bootstrap/app.go` imports the `config` package and passes `config.Boot` to `WithConfig`. Go executes every `init()` in that package, including a newly published config file, before application boot. Keep this import when extending the host. Publishing a config file creates source code; rebuild or restart the application to use it.

## Exercise an actual migration

Run the native Artisan examples in this section **from `workbench/`**, after setup. Booting the app and running `migrate` with the default settings do **not** register the bundled example migration. Opt in explicitly for development:

```sh
WORKBENCH_MIGRATIONS=true go run . artisan migrate
WORKBENCH_MIGRATIONS=true go run . artisan migrate:status
WORKBENCH_MIGRATIONS=true go run . artisan migrate:rollback
```

These are Goravel's actual commands against the local SQLite database at `database/workbench.sqlite`. The package migration creates `skeleton_records` with an ID, name, and timestamps. Rollback removes that table. Keep `WORKBENCH_MIGRATIONS=true` for rollback so the migration remains registered. `make migrate` and `make rollback` set it for you. For a separate database, set `DB_DATABASE` to another file path whose parent directory exists.

`bootstrap/migrations.go` contains the normal `Migrations()` registration function so native package setup can add a published host migration. A native application callback adds the bundled example only when `WORKBENCH_MIGRATIONS=true`, after Goravel registers the host migrations and before Artisan runs. If a registered migration has the package example's signature, it takes precedence and the bundled version is not added a second time. Publishing or registering a migration does not execute it.

## Try resource publishing

Run these commands **from `workbench/`**. The workbench is a development host for the package's native commands:

```sh
go run . artisan skeleton:publish --tag stubs
go run . artisan skeleton:publish --tag migrations
```

The stub command creates editable files in `stubs/skeleton`. Edit `greeting.stub` and request `/skeleton` to see the host override on the next read. The workbench already contains `config/skeleton.go`; publishing config preserves that existing file unless you explicitly request the publisher's force option. Use version control to review generated config, providers, migrations, and stubs before keeping them.

The workbench registers the package provider directly, so local development is ready before you create a repository or release. See the [package README](../README.md) and [publication guide](../docs/PUBLISHING.md) for native `package:install` and `package:uninstall` in other Goravel applications.

## Test the integration

From `workbench/`:

```sh
go test ./...
```

The tests boot a genuine Goravel application and exercise:

- HTTP requests through the native Gin-backed route, including invalid input.
- A partial host config override while absent keys keep package defaults.
- Package resolution through the registered container singleton and the actual native Artisan command using the host's greeting override.
- Default migration opt-out, verified against an actual SQLite schema.
- Opted-in `migrate` and `migrate:rollback`, checking that the table and column appear and the table is removed.
- Native migration publication into a temporary host copy, followed by editing the published migration, rebuilding, and checking that SQLite contains the host-only column. The test enables the optional bundled callback too and verifies that the migration signature is registered exactly once before rolling it back.

Goravel 1.18's application and driver facades have process-global state. Each scenario runs in a fresh child test process with its own temporary SQLite file, rather than reusing a global container across scenarios. The publishing acceptance test invokes the Go command to rebuild its temporary host and does not modify your workbench files. HTTP tests use Go's recorder through Goravel's real `ServeHTTP`; they do not bind a TCP port. Run the app and curl commands above to exercise the network listener as well.

Because this is a nested module, `go test ./...` from the package root does not include it. Run the workbench tests separately or return to the package root and run `make verify`, which checks both modules.

## Where to extend it

| File | Responsibility |
| --- | --- |
| `main.go` | Start the framework's runners; native Artisan is handled during boot. |
| `bootstrap/app.go` | Configure the native application builder. |
| `bootstrap/providers.go` | Register framework, driver, and package service providers. |
| `bootstrap/migrations.go` | Select host and optional package migrations without duplicates. |
| `config/` | Host configuration, including a small package override. |
| `app/http/controllers/skeleton_controller.go` | Resolve the registered package through the native container and use it in a sample HTTP action. |
| `routes/web.go` | Wire the sample controller into the native Goravel router. |
| `workbench_test.go` | Run isolated native HTTP and SQLite integration scenarios. |
| `../cmd/workbench/` | Prepare dependencies/environment and launch the native development application. |

Use this host application as the package's example app and integration test harness. Optional Inertia development belongs in a host frontend integration; the package and this workbench do not require a JavaScript build.

## Upstream references

- [Goravel 1.18 application builder](https://github.com/goravel/framework/blob/v1.18.0/foundation/application_builder.go)
- [Official Goravel application](https://github.com/goravel/goravel/tree/v1.18.x)
- [Gin route adapter v1.18.0](https://github.com/goravel/gin/tree/v1.18.0)
- [SQLite adapter v1.18.0](https://github.com/goravel/sqlite/tree/v1.18.0)
