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
| `skeleton.paths.stubs` | `stubs/skeleton` | Application override directory, relative to the host base path |
| `skeleton.resources.greeting_stub` | `greeting.stub` | Relative stub selected for greeting rendering |

The published config demonstrates `SKELETON_ENABLED` and `SKELETON_GREETING` environment values. Other keys can also use the application's ordinary `Config().Env(...)` calls. Defaults are intentionally small and meaningful; each real package should expose its own domain options through the same mechanism.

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

Package code resolves the selected implementation through `skeleton.Resolve(app)`. It must not create a concrete service directly at points where application substitution is intended. Provider/config names and paths are updated by the package configurator for each generated package.
