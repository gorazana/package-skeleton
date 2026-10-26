# Building a real Goravel package

Start with [package architecture](ARCHITECTURE.md) for models, actions, queries, services, HTTP, registration, and test placement. [Frontend integration](FRONTEND.md) covers views, templ, and Inertia.

Replace the greeting example with your package's domain service while keeping the native integration boundary. Keep `contracts.Service` narrow enough for application substitution. Bind implementations during `ServiceProvider.Register`; register commands, resources, routes or other integrations during Boot, after dependencies are registered.

## Start with the files already generated

Configuration applies your Go package identifier to the domain files. For a `settings` package, start with `contracts/settings_service.go`, `core/services/settings_service.go`, `core/providers/settings_service_provider.go`, and the root `settings_service_provider.go`. HTTP selections add `settings_controller.go` and `settings_request.go`; database selections add `settings_record.go`, `create_settings_record.go`, `find_settings_record.go`, and a matching migration. The workbench calls your package through `app/services/settings_service.go`. Repository names may contain hyphens; Go identifiers use underscores. The configurator's JSON lists the exact files emitted.

The greeting operation is a runnable example inside those files. Replace it with your domain operation; the configurator supplies naming and integration, not a settings, billing, or authentication implementation. Shared entry points such as `package.go`, `config/options.go`, `routes/web.go`, and installation commands keep their role names.

For your first feature:

1. Define the consumer-facing operation in `contracts/skeleton_service.go`, then implement it in `core/services/skeleton_service.go`. Keep the root `New`, `Resolve`, and facade entry points as conveniences for consumers.
2. Add values to `config/options.go`: the typed field, `DefaultOptions`, `LoadOptions`, and `Validate`. Add the matching key and environment default to `config/skeleton.go.stub`. Read the resolved option in the implementation. Cover the default, a host override, and invalid values with tests.
3. Wire dependencies in `core/providers/skeleton_service_provider.go`. The root `skeleton_service_provider.go` stays the native installation entry. Declare required native facilities with the provider relationship and document any host driver requirement.
4. Extend the selected HTTP, command, or persistence example where your feature needs it. Supply a context-bound query or transaction to actions and queries. Keep workbench code as the consuming application.
5. Exercise the operation through the workbench facade or HTTP endpoint, then run `make verify` and `make coverage-all`. Update the public README with the installation command, configuration, usage, and errors for your actual domain.

HTTP, database, and business command examples depend on the selected components in `package.gorazana.json`. Packages generated without a component intentionally omit its example files. Configuration, validated options, service contracts, provider/facade wiring, setup, publication policy, consumer tests, CI, release tooling, and coverage commands are already supplied for framework packages. Plain libraries use their own smaller Go-only layout.

## Give consuming applications one clear path

Install from the application's root with `go run . artisan package:install github.com/gorazana/package-skeleton@v0.1.0`. Replace `v0.1.0` with a release you have published. The native setup registers the package provider; application code then uses the public facade or `skeleton.Resolve(app)`. A consumer can use bundled defaults immediately without publishing configuration.

Document only the resources your package enables. Publish configuration when a consumer needs editable values, a provider when it needs a maintained replacement hook, and stubs when it needs resource overrides. Publication preserves existing files. The application owns framework drivers and explicitly runs migrations; installation does not change its schema. Keep route registration opt-in unless your documented contract requires it.

For behavioral replacement, expose a narrow contract and use `ServiceProvider.Factory`; the factory receives the host application and validated options. Configuration sets values, while the factory chooses executable behavior. The workbench tests already demonstrate replacing and refreshing the native binding. See [configuration](CONFIGURATION.md) for precedence and [publishing](PUBLISHING.md) for resource ownership and upgrade behavior.

## Framework facilities first

| Need | Native Goravel facility |
| --- | --- |
| Service lifecycle and dependency ordering | ServiceProvider and optional Relationship |
| Dependencies and application replacements | Container Bind, Singleton, Instance, Make, and Fresh |
| Application access | Package `facades/` with an optional application `app/facades` wrapper |
| Console commands | `core/console/commands/`, contracts/console.Command, and app.Commands |
| Package installation | setup command, packages.Setup and packages/modify |
| Config and environment | Goravel Config with explicit per-key defaults |
| Published assets | app.Publishes and vendor:publish with named groups |
| Schema changes | schema.Migration and native migration registration/execution |
| Persistence | ORM/query builder plus the application's chosen database adapter |
| Web behavior | Route/controller/middleware contracts and the host's HTTP driver |
| Files, queues, mail and cache | Goravel facades/contracts and their selected drivers |
| Background lifecycle | Optional provider Runners with graceful Shutdown |
| Testing | Go testing, Goravel test APIs and an actual consuming workbench |

Declare only dependencies a package actually uses. A relationship declaration orders available providers; it does not install a missing Schema, Route, Session or external driver automatically. Document installation requirements and fail clearly when a required facility is missing.

## Familiar structure

The root provider is a thin native entry. Implementations live under the package's own `core/`, with options and editable configuration in `config/`, and explicit route declarations in `routes/`. See [package architecture](ARCHITECTURE.md) for the directory and registration map. The workbench contains a real application with providers, controllers, services, facades, and a tested ORM model. Expand these existing directories as responsibilities grow. Add focused subpackages for larger domains, and introduce `core/repositories/`, `core/events/`, or `core/jobs/` when those features are needed. Keep replaceable public interfaces in `contracts/`, and keep the root service provider and setup entry point easy to find.

For route-enabled packages, expose route enablement, prefix and middleware configuration. Use the application's authentication/authorization and chosen HTTP driver. Keep public endpoints opt-in when the package is primarily administrative. For HTTP clients, accept context and configure timeout/retry behavior through package options and Goravel's native client where applicable.

For additional stubs, add bundled files under `resources/stubs` and append their relative names to `internal/metadata.Stubs`. Installation and publication derive their maps from that collection. The example default selects its first entry. Read resources through the same application-first loader. For static web assets, use package-specific publication destinations and document build/upgrade behavior. For translations or views, use the framework's supported lookup facilities; do not promise Laravel's exact namespace/override semantics without an integration test.

## Workbench discipline

The workbench is the consumer of the extension. Keep package code in the parent module and application setup in the workbench. Add the framework facilities a package needs to the workbench, then exercise real workflows there. Avoid growing the skeleton into a complete business application.

The included host demonstrates native configuration/bootstrap, HTTP through an application service and facade, container replacements, and SQLite model and migration workflows. An Inertia page, queue worker or provider sandbox should be an intentional optional extension with its own dependency and test requirements. A reusable `goravel-workbench` package can be extracted after multiple packages demonstrate the same hosting requirements.

## Start without an example domain

Pass `--no-example` to `go run ./cmd/configure` together with your normal identity/destination flags. This retains typed configuration, a native provider, setup/publication/ownership, consumer tests, CI, release tooling and coverage. It omits the greeting API, service contract/facade, routes, commands, models, stubs and migrations. Add your domain contract and implementation when you know the consumer API. Example component and migration flags cannot be combined with this option. Plain libraries already use a separate Go-only layout.

## Schema changes and root database tests

Declare every publishable migration in the ordered `internal/metadata.Migrations` collection with its concrete Go type name and source filename. Add its native constructor to the implementations slice in `database/migrations.All`. The registry validates that each descriptor has a constructor; the workbench uses the registry and prefers each published host migration independently. Keep applied signatures and existing descriptors stable. Append a new migration for a later schema change. Empty stub and migration collections are valid; lifecycle tests exercise generic package markers rather than an example table or response.

Database-enabled packages include `internal/testapp.Run(t, func(t *testing.T, app foundation.Application) { ... })`. It boots a real Goravel application with a temporary SQLite database in an isolated test process, forwards coverage to the parent run, and shuts down connections afterward. See `core/actions/store_sqlite_test.go` for transactions, rollback after database errors and concurrent writers. These tests count toward root package coverage. Use the workbench to verify actual host wiring and add integration tests against the production database where behavior differs. `internal/testsupport.NewApplication()` supplies an initialized native container for provider tests; it avoids nil embedded application methods and leaves the global application untouched.

## JSON request bodies

The optional routes include `GET /<prefix>/greet` and `POST /<prefix>/greet`. The POST example requires the canonical lowercase `Content-Type: application/json` (an optional charset is accepted). Goravel 1.18 dispatches its cached JSON parser using that token; the example rejects mixed-case tokens with 415 so they cannot silently lose input:

```sh
curl -X POST http://localhost:3000/skeleton/greet \
  -H 'Content-Type: application/json' -d '{"name":"Ada"}'
```

The controller binds JSON to catch malformed bodies, then uses the form request for field validation and normalization. Goravel's HTTP adapter reads and caches request input before the controller runs. Form parsing can consume the original body, so reading `ctx.Request().Origin().Body` yourself may return EOF. Use `Bind`, `All`, or `ValidateRequest` for parsed input; choose and document a content type. If your feature needs raw bytes (for example a signed webhook), verify the adapter's body handling and preservation explicitly. The example returns 415 for other content types, 400 for malformed JSON, and 422 for invalid fields.
