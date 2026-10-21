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

On Linux, the `make verify` race-detector checks also need cgo enabled and a C
compiler such as GCC or Clang.

The included workbench is a separate, runnable Goravel module with a local module
replacement pointing at this package. Optional Inertia integration has its own
requirements; see [Inertia](docs/INERTIA.md).

## Start developing this package

If you just generated this directory, its module, Go package, setup references,
configuration names, commands, providers, migrations and workbench already use
your chosen identity. Open this directory in your editor and develop the package
here. The greeting service is starter behavior to replace with your own features.

You can run the included Goravel application before creating a GitHub repository
or publishing a release. The workbench imports this package using
`replace {{MODULE}} => ..`, so it uses the parent package source on the next build.
From the package root:

```sh
cd workbench
cp .env.example .env
go mod download
go run . artisan key:generate
go run . artisan skeleton:greet Ada
go run .
```

The command prints `Hello, Ada!`. With the server running, open
`http://127.0.0.1:3000/skeleton?name=Ada` to exercise the package through HTTP.
Stop it with Ctrl-C, edit the package source, then run it again.

The workbench includes the real Goravel framework, an HTTP route and optional
SQLite migrations. See [workbench documentation](workbench/README.md) for
configuration, publishing and integration checks, and [Extending the package](docs/EXTENDING.md)
for where to implement your functionality.

From this package's root, `make verify` runs the combined package and workbench
checks. Generation does not initialize Git or create a remote repository; commit
this directory into its own repository when you are ready to publish it.

## Install into a Goravel application

After this module is available from its repository, run these commands from a
consuming Goravel application's root:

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
