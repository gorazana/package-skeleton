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

The shell examples use a Bash-compatible shell on Linux or macOS, or Git Bash / WSL
on Windows. Start each section from the directory it names. Artisan commands run
from a Goravel application's root; the package root itself is a Go library.

## Start developing this package

If you just initialized this directory, its module, Go package, setup references,
configuration names, commands, providers, migrations and workbench already use
your chosen identity. Open this directory in your editor and develop the package
here. The greeting service is starter behavior to replace with your own features.

You can run the included Goravel application before creating a GitHub repository
or publishing a release. The workbench imports this package using
`replace {{MODULE}} => ..`, so it uses the parent package source on the next build.
From the package root:

```sh
go run ./cmd/workbench serve
```

The command prepares the package and workbench dependencies, creates
`workbench/.env` if needed, generates a missing application key, and starts the
native Goravel server from the correct directory. Existing environment settings
and nonempty keys are preserved. There is no need to copy environment files or
run separate dependency and key-generation commands.

With the server running, open
`http://127.0.0.1:3000/skeleton?name=Ada` to exercise the package through HTTP.
The response is `{"message":"Hello, Ada!"}`. Stop it with Ctrl-C, edit the package
source, then run the same command again. Your terminal stays in the package root.

To prepare dependencies and environment without starting a server, run
`go run ./cmd/workbench setup`. `install` is an alias for `setup`. The workbench
command remains part of this package after the one-time initializer is removed.

The workbench includes the real Goravel framework, your registered service provider,
a sample controller under `workbench/app/http/controllers/`, its HTTP routes, native Artisan
commands and optional SQLite migrations. The controller uses the package through
the framework container, so application overrides apply to the example too.
See [workbench documentation](workbench/README.md) for
configuration, publishing and integration checks, and [Extending the package](docs/EXTENDING.md)
for where to implement your functionality.

From this package's root, `make verify` runs the combined package and workbench
checks. Initialization preserves existing Git metadata. Check that your remote
points at your own repository before committing and pushing your package.

## Install into a Goravel application

The workbench already registers this package's provider. To install the package
into a separate Goravel application, first make the module available from its
repository. Then run this command from the **consuming application's root**:

```sh
go run . artisan package:install {{MODULE}}@main
```

`@main` selects the development branch; replace it if your branch has another
name. For a release, use an existing version tag such as `@v0.1.0` instead.
The command downloads the module and runs native setup. For a private repository,
configure Git credentials and Go's `GOPRIVATE` setting for the module before
installation.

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

Run these commands from **`workbench/` or a consuming Goravel application's root**.
If you are in this package's root after using the workbench helper, first run
`cd workbench`.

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

Starting again from the package root, run workbench tests in its module directory:

```sh
cd workbench
go test ./...
go vet ./...
```

The package retains runtime, publication, and integration tests. The one-time
configurator and template-generation tests are removed during initialization.
The workbench setup command prepares dependencies and environment; it does not
run the verification suite or create Git commits.

- [Testing and compatibility](docs/TESTING.md)
- [Extending the package](docs/EXTENDING.md)
- [Release process](docs/RELEASING.md)
- [Contributing](CONTRIBUTING.md)
- [Security reporting](SECURITY.md)
- [Changes](CHANGELOG.md)

## License

[MIT](LICENSE).
