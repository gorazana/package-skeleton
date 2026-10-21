# Goravel Package Skeleton

A configurable **Goravel extension package** template, with a real Goravel development workbench. It uses the framework's service providers, container, Artisan, package setup, resource publication and migration APIs. Laravel and Spatie informed the authoring workflow; Goravel defines the integration contract.

## Start with the workbench

Requirements: Go 1.25 or later, Git, and a working Go module download connection. The workbench adds the official Gin and SQLite adapters in its own module. The core package pins Goravel framework v1.18.0.

```sh
go mod download
cd workbench
cp .env.example .env
go mod download
go run . artisan key:generate
go run . artisan list
go run . artisan skeleton:greet Ada
go run .
```

Follow [workbench/README.md](workbench/README.md) for its HTTP address, environment options and migration exercise. The workbench uses a local `replace ... => ..`: changing the package root and rebuilding the workbench exercises the current package source. It does not need a GitHub release of the package.

Run the full development checks from the repository root:

```sh
make verify
```

## Create your next Goravel package

The output directory must not already exist; its parent must exist. Generation does not modify this template or automatically run Git/network commands.

```sh
go run ./cmd/configure \
  --module github.com/elcomware/goravel-audit \
  --package audit \
  --output ../goravel-audit \
  --description "Auditing for Goravel applications" \
  --author "Elcomware" \
  --dry-run

go run ./cmd/configure \
  --module github.com/elcomware/goravel-audit \
  --package audit \
  --output ../goravel-audit \
  --description "Auditing for Goravel applications" \
  --author "Elcomware"

cd ../goravel-audit
make verify
```

Add `--with-migrations` when the generated package should register its bundled example migration on installation. The default keeps migration registration optional. The generated workbench stays available in either profile.

The configurator changes module paths, Go identifiers, configuration/environment names, command prefixes, publication tags and provider/migration names consistently. It generates from a reviewed manifest; template research and authoring tools are omitted from the generated package.

## Native application installation

In an existing Goravel application, install a tagged package release or an explicitly chosen development revision:

```sh
go run . artisan package:install github.com/elcomware/goravel-package-skeleton@main
go run . artisan skeleton:greet Ada
```

This first repository is a private template until the owner chooses its audience. Private-module access uses the developer's normal Git credentials and Go `GOPRIVATE` configuration. Prefer generating a new package or the included local workbench when developing this template.

The package remains functional without publishing configuration or stubs. Goravel installs the native provider into the host's bootstrap. [PUBLISHING.md](docs/PUBLISHING.md) explains legacy provider support, compiled source selection and migration registration.

## Customize the application

```sh
go run . artisan skeleton:publish --tag=config
go run . artisan skeleton:publish --tag=stubs
go run . artisan skeleton:publish --tag=provider
```

| Resource | Application ownership and precedence |
| --- | --- |
| Configuration | Published `config/skeleton.go` loads through ordinary Goravel configuration. Each provided key overrides its package default. |
| Stubs | Published `stubs/skeleton/greeting.stub` is read first. An absent file falls back to the embedded package file. |
| Provider | Published `app/providers/skeleton_service_provider.go` replaces the bundled provider registration after synchronization and rebuild. |
| Migrations | Published migration source replaces the bundled registration when enabled; publication does not execute database changes. |
| Service | The application can replace the package's `contracts.Service` binding or provide a provider factory. |

Existing application files are preserved by default. `--force` deliberately replaces the selected published files. `--tag=all` includes config, provider and stubs, plus migrations when the generated migration feature is enabled. `--tag=migrations` is an explicit opt-in.

Goravel's own publishing command is also supported:

```sh
go run . artisan vendor:publish --package=github.com/elcomware/goravel-package-skeleton --tag=skeleton-config
```

After publishing Go providers or migrations directly through `vendor:publish`, rerun native `package:install` for that package to synchronize registrations, then rebuild. The package-specific publish command performs both steps in one operation.

## Repository map

| Path | Responsibility |
| --- | --- |
| `service_provider.go` | Native container binding, publication groups and Artisan commands |
| `options.go`, `service.go`, `contracts/` | Typed, replaceable example package behavior |
| `setup/` | Native `package:install` / `package:uninstall` entry point |
| `commands/` | Package Artisan commands |
| `resources/publish/` | Application config/provider source templates |
| `internal/resources/` | Embedded stubs and application-first resource resolution |
| `internal/installation/` | Native AST wiring and published-source selection |
| `database/migrations/` | Optional native migration example |
| `workbench/` | A real consuming Goravel application with HTTP and SQLite |
| `cmd/configure/`, `internal/scaffold/` | Template authoring command and manifest-driven generation |
| `tests/integration/` | Actual host install/publish/override/uninstall acceptance |

## Developer guides

- [Configuration and overrides](docs/CONFIGURATION.md)
- [Publishing and installation](docs/PUBLISHING.md)
- [Extending a generated package](docs/EXTENDING.md)
- [Testing and evidence](docs/TESTING.md)
- [Initial verification record](docs/VERIFICATION.md)
- [Optional Goravel Inertia](docs/INERTIA.md)
- [Releases](docs/RELEASING.md)
- [Research and verified upstream sources](docs/research/GORAVEL_PACKAGE_FOUNDATION.md)

The workbench is included directly in this first template. A standalone `goravel-workbench` package is a possible later extraction; it is not an assumed third-party dependency.
