# {{PACKAGE}}

{{DESCRIPTION}}

Maintained by {{AUTHOR}}. Module: `{{MODULE}}`.

This package uses Goravel's native service provider, container, configuration,
Artisan, publishing, and package setup APIs. Applications can replace the service,
publish and edit configuration or providers, and override individual bundled stubs.

## Requirements

- Go 1.25.0 or newer.
- Goravel framework v1.18.0 for the verified baseline.
- A Goravel host application for installation and Artisan commands.

The included workbench is a separate, runnable Goravel module with a local module
replacement pointing at this package. Optional Inertia integration has its own
requirements; see [Inertia](docs/INERTIA.md).

## Install into a Goravel application

From the host application root:

```sh
go get {{MODULE}}
go run . artisan package:install {{MODULE}}
```

Rebuild or restart the host after installation. Native setup registers the package
provider in the host source. Modern `bootstrap/providers.go` and legacy
`config/app.go` provider registration are supported.

Try the example command:

```sh
go run . artisan skeleton:greet Ada
```

The command prefix is configurable. If your application changes
`skeleton.commands.prefix`, use the configured prefix instead.

## Use the public API

For an independently configured instance:

```go
import skeleton "{{MODULE}}"

service, err := skeleton.New(skeleton.DefaultOptions())
if err != nil {
    return err
}
message, err := service.Greet("Ada")
```

Inside an application integration point, use `skeleton.Resolve(app)` to obtain the
implementation selected through the Goravel container. The `contracts.Service`
interface and `ServiceProvider.Factory` hook support application-specific behavior.
See [configuration and customization](docs/CONFIGURATION.md).

## Publish application overrides

The package publication command uses native Goravel publishing, then synchronizes
Go provider and migration registrations:

```sh
go run . artisan skeleton:publish --tag=config
go run . artisan skeleton:publish --tag=provider
go run . artisan skeleton:publish --tag=stubs
```

| Resource | Native publication tag | Application behavior |
| --- | --- | --- |
| Configuration | `skeleton-config` | Published values override individual package defaults. Explicit false and empty values are retained. |
| Provider | `skeleton-provider` | The application-owned `{{PROVIDER}}` becomes the selected provider. Its embedded provider keeps the normal package behavior. |
| Stubs | `skeleton-stubs` | The configured application directory takes precedence per file. Missing files use bundled defaults. |
| Example migration | `skeleton-migrations` | Publication registers the application copy. It does not execute database changes. |

Existing application files are preserved unless you explicitly pass `--force`.
Go configuration, providers, and migrations take effect after a rebuild or restart.
An invalid or unreadable existing stub returns an error instead of hiding the problem
behind a bundled fallback.

You may use `vendor:publish` directly and then run `package:install` again to
synchronize the compiled registrations. Read [publication and overrides](docs/PUBLISHING.md)
for native commands, host paths, migration selection, and uninstall behavior.

## Migration profile

Bundled example migration registration enabled at generation: **{{MIGRATIONS}}**.

Explicitly publishing the migration opts into its registration even when the bundled
profile is disabled. The package's install and publish commands never run migrations.
Review any migration before executing it through the host's normal database workflow.

## Develop in the workbench

The workbench imports this package using `replace {{MODULE}} => ..`, so changes to
the parent package are used directly. From the package root:

```sh
cd workbench
cp .env.example .env
go mod download
go run . artisan key:generate
go run . artisan list
go run . artisan skeleton:greet Ada
go run .
```

The workbench includes a real Goravel HTTP route and an optional SQLite development
path. See [workbench documentation](workbench/README.md) for its configuration,
server address, endpoint, database setup, and integration checks.

## Verify and maintain

From the package root:

```sh
go test ./...
go vet ./...
go test -tags=integration ./tests/integration
```

Run workbench tests from its module directory:

```sh
cd workbench
go test ./...
go vet ./...
```

The package retains runtime, publication, and integration tests. The authoring
configurator and template-generation tests are kept in the upstream template.
Generation itself does not install dependencies, run tests, or create Git commits.

- [Testing and compatibility](docs/TESTING.md)
- [Extending the package](docs/EXTENDING.md)
- [Release process](docs/RELEASING.md)
- [Contributing](CONTRIBUTING.md)
- [Security reporting](SECURITY.md)
- [Changes](CHANGELOG.md)

## License

[MIT](LICENSE).
