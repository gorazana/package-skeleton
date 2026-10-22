# Building a real Goravel package

Start with [package architecture](ARCHITECTURE.md) for models, actions, queries, services, HTTP, registration, and test placement. [Frontend integration](FRONTEND.md) covers views, templ, and Inertia.

Replace the greeting example with your package's domain service while keeping the native integration boundary. Keep `contracts.Service` narrow enough for application substitution. Bind implementations during `ServiceProvider.Register`; register commands, resources, routes or other integrations during Boot, after dependencies are registered.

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

For additional stubs, add bundled files under `resources/stubs`, publish them in a named group and read them through the same application-first loader. For static web assets, use package-specific publication destinations and document build/upgrade behavior. For translations or views, use the framework's supported lookup facilities; do not promise Laravel's exact namespace/override semantics without an integration test.

## Workbench discipline

The workbench is the consumer of the extension. Keep package code in the parent module and application setup in the workbench. Add the framework facilities a package needs to the workbench, then exercise real workflows there. Avoid growing the skeleton into a complete business application.

The included host demonstrates native configuration/bootstrap, HTTP through an application service and facade, container replacements, and SQLite model and migration workflows. An Inertia page, queue worker or provider sandbox should be an intentional optional extension with its own dependency and test requirements. A reusable `goravel-workbench` package can be extracted after multiple packages demonstrate the same hosting requirements.
