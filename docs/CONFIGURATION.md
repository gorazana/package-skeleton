# Configuration and application overrides

## Precedence

The host's Goravel configuration is authoritative. `LoadOptions` reads individual keys with package defaults. It never replaces the host's configuration map. Unpublished configuration works; a partial application configuration only changes the keys it supplies. Explicit `false` and an empty greeting remain explicit values.

Publish the editable application file:

```sh
go run . artisan skeleton:publish --tag=config
```

| Key | Default | Meaning |
| --- | --- | --- |
| `skeleton.enabled` | `true` | Disable the example service's behavior without removing installation |
| `skeleton.greeting` | `Hello` | Greeting text supplied to the selected template |
| `skeleton.default_name` | `Goravel` | Name used when the caller supplies an empty name |
| `skeleton.max_name_length` | `256` | Maximum Unicode character count, validated from 1 to 100000 |
| `skeleton.commands.enabled` | `true` | Register the package's greet/publish Artisan commands |
| `skeleton.commands.prefix` | `skeleton` | Package command prefix; lowercase identifier with digits, `_` or `-` |
| `skeleton.routes.enabled` | `false` | Register the package's optional HTTP endpoint |
| `skeleton.routes.prefix` | `skeleton` | Literal route prefix such as `tools/example`, without slash edges or traversal |
| `skeleton.routes.middleware` | `nil` | Ordered native `[]http.Middleware` instances supplied by the application |
| `skeleton.paths.stubs` | `stubs/skeleton` | Application override directory, relative to the host base path |
| `skeleton.resources.greeting_stub` | `greeting.stub` | Relative stub selected for greeting rendering |

The publishable source lives in `config/skeleton.go.stub`; typed defaults and validation live in `config/options.go`. The published file demonstrates environment values for each scalar setting, including command/route enablement, prefixes, input limits, and stub paths. Set values directly or use the application's ordinary `Config().Env(...)` calls. Middleware remains typed Go configuration. Defaults are intentionally small and meaningful; each real package should expose its own domain options through the same mechanism.

Changes to Go configuration files require rebuilding/restarting the application. Options are resolved when the service singleton is first requested. Restart or refresh the relevant binding when intentionally changing configuration in a running process. Changing a published stub is observed on the next greeting call; templates are read per call.

## Stub resolution

An existing application file wins over the embedded file. Missing files fall back individually. A malformed template, directory in place of a file, permission error, or escaping symlink produces an error. It is not silently replaced with a bundled file. Resource names cannot be absolute or traverse directories.

```sh
go run . artisan skeleton:publish --tag=stubs
```

For example, the application can change the stub to:

```gotemplate
Welcome {{.Name}} — {{.Greeting}}
```

The renderer exposes `Greeting` and `Name`; missing template keys are errors. An empty `paths.stubs` disables application stub lookup for the service. Configure a relative directory to keep publishing and application resource ownership inside the host project.

## Replacing package behavior

The application may replace the Goravel container binding `skeleton.Binding` with a type implementing `contracts.Service`, or set `ServiceProvider.Factory`. Publish the application provider for a maintained customization point:

```sh
go run . artisan skeleton:publish --tag=provider
```

Its `Register` method calls the bundled provider, then provides a location to register application-specific bindings. Its embedded provider supplies `Boot` and `Relationship`; override these methods explicitly when needed. If overriding Boot, call the embedded provider when you want its publication and commands retained.

## Facade access

Applications can use the selected implementation through the package facade:

```go
import "github.com/elcomware/goravel-package-skeleton/facades"

message, err := facades.Skeleton().Greet("Ada")
```

The workbench wraps this in `app/facades/skeleton.go` and calls it from an application service. The package facade resolves from Goravel's current application on every call and keeps no extra cache. Goravel owns singleton caching; after replacing an already-resolved binding, call `app.Fresh(skeleton.Binding)` so later requests use the replacement. The native workbench tests demonstrate this behavior.

A missing or invalid binding causes the facade to panic with the resolution error, matching the framework facade style. Use `skeleton.Resolve(app)` when the caller should handle resolution failures explicitly.

Package integration code resolves the selected implementation through `skeleton.Resolve(app)`. It must not create a concrete service directly at points where application substitution is intended. Provider/config names and paths are updated by the package configurator for each generated package.

## Package routes

The optional package endpoint is `GET /<routes.prefix>/greet`. It is disabled by default. The workbench explicitly enables it to demonstrate package-owned HTTP behavior alongside the application's own controller.

Set `routes.enabled` to true in the consuming application and supply its normal Goravel HTTP router/driver. Add native middleware objects to `routes.middleware`; the package attaches them to its route group. Registration happens in `core/providers/service_provider.go` during Boot. Models, actions, queries, requests, responses, and their registration points are mapped in [Architecture](ARCHITECTURE.md).
