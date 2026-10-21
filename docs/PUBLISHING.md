# Native Goravel installation and publishing

## Installation

The module exposes the conventional `setup` command. Goravel's `package:install` downloads the module, invokes its setup program, and updates the consuming application's Go source. The setup program uses `packages.Setup`, `modify.RegisterProvider` and corresponding native helpers. The Go repository name and package identifier may differ; explicit aliases keep a hyphenated module path valid.

Install selects the published application provider if the expected application file exists; otherwise it selects the package provider. Repeating installation must not duplicate registrations. The same selection is applied during publication synchronization. Modern `foundation.Setup()` hosts and legacy config-based provider lists are supported; migration synchronization targets modern bootstrap hosts.

## Publication groups

| Native tag | Default target | Selection |
| --- | --- | --- |
| `skeleton-config` | `config/skeleton.go` | Native host config values override per-key defaults |
| `skeleton-provider` | `app/providers/skeleton_service_provider.go` | Application provider registration replaces the package provider |
| `skeleton-stubs` | `stubs/skeleton/greeting.stub` | Per-file application override, then embedded fallback |
| `skeleton-migrations` | `database/migrations/create_skeleton_records.go` | Application migration replaces bundled migration registration |

Host directory settings use Goravel's configured paths. The application stub directory is configurable. Publication choices are available through both native `vendor:publish` and the package Artisan publish command. The latter additionally synchronizes compiled source registrations and verifies results.

```sh
go run . artisan skeleton:publish --tag=provider
go run . artisan skeleton:publish --tag=migrations
```

The package command uses `--force` only to replace selected published files. It does not pass that option to native setup, where the framework interprets force as continuing after modification errors. Source wiring failures remain errors.

## Why Go resources need synchronization

An application provider or Go migration is compiled code. The framework cannot execute a newly copied Go file inside an already running binary. Publication therefore copies the resource, changes the native bootstrap registration, and reports that a rebuild is required.

For users invoking native publishing directly:

```sh
go run . artisan vendor:publish --package=github.com/elcomware/goravel-package-skeleton --tag=skeleton-provider
go run . artisan package:install github.com/elcomware/goravel-package-skeleton@main
```

Use the installed version or chosen revision instead of `@main` for a released package. When using a local replace directive, direct local setup execution is also possible from the host:

```sh
go run github.com/elcomware/goravel-package-skeleton/setup install --main-path="$(go list -m)"
```

The `--main-path` value is the consuming application's module from its `go.mod`;
the shell expression above reads it from the current host directory. Native
`package:install` supplies this argument automatically. Direct setup execution
must supply it because the compiled setup program otherwise identifies its own
package module as the application.

After removing an application provider override file deliberately, rerun setup to select the bundled provider. This is an explicit source synchronization operation, not a filesystem watcher or an automatic write during application boot.

## Migrations

The example migration is optional. A generated package with `--with-migrations` registers its bundled migration on installation. Publishing the migration explicitly opts into its host registration even in a package generated without that default feature. The published and bundled migration must never both be registered for the same signature.

Publication and installation do not run `Up` or `Down`. The application chooses when to run native `artisan migrate` and rollback commands after configuring Schema and a database driver. The workbench includes SQLite for testing this behavior locally.

Once a migration has been applied, keep its signature and historical table definition stable. Subsequent schema changes belong in a new migration. Do not make old migration table names depend on mutable environment configuration.

## Uninstall

```sh
go run . artisan package:uninstall github.com/elcomware/goravel-package-skeleton
```

Uninstall deactivates provider and example migration registrations. Published configuration, providers, stubs, and migrations remain application-owned files. It never rolls back or drops data. Retained Go files can still import the module, so `go mod tidy` may legitimately retain that dependency until the application removes those imports itself.

If a source modification fails, inspect the returned error and Git diff, repair the host source, then rerun setup. Unsupported/custom bootstrap forms are reported rather than silently guessed. Native source helpers are used; arbitrary rewrites of an application's bootstrap are outside the contract.

Goravel v1.18.0's outer `package:install`/`package:uninstall` commands can print a
setup subprocess error without returning a nonzero status. This package's setup
program does return nonzero on failure. For automation that needs a strict exit
status with an already downloaded module, use direct setup with the host's
`--main-path` argument and check that status; always inspect the resulting source
diff. The package-specific publish command also verifies actual output files.
