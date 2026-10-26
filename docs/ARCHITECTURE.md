# Package architecture

This template separates the reusable Goravel package from the application that consumes it. Package implementation belongs in the root module's `core/` tree. The workbench has its own `app/` tree, framework configuration, drivers, environment, and development tooling.

The names make ownership visible in imports: `github.com/acme/goravel-example/core/models` is reusable package code, while `github.com/acme/application/app/models` belongs to an application. `core/` groups package implementation without changing native Goravel provider registration, config paths, or published application paths. It is an organizational convention; integration is defined by the provider and contracts, not by the parent directory's name.

The root `package.go` and `skeleton_service_provider.go` are small public entry points. They expose the package API and the provider used by native installation; business features belong in the directories below.

## Where code belongs

| Package path | Put here | Included example |
| --- | --- | --- |
| `core/services/` | Domain services and replaceable implementations | Configurable greeting service |
| `core/actions/` | One application operation, especially a write/use case | Create a record through an injected native ORM query |
| `core/queries/` | Read operations and reusable query logic | Find a record by ID |
| `core/models/` | Package-owned Goravel ORM models | `SkeletonRecord`, matching the optional migration |
| `core/http/controllers/` | HTTP orchestration and response selection | Package greeting endpoint |
| `core/http/requests/` | Native form requests and input validation | Greeting request |
| `core/http/responses/` | Response payload types and presenters | Greeting JSON payload |
| `core/http/middleware/` | Native Goravel middleware | An enabled-service check; host middleware is configurable |
| `core/providers/` | Container bindings and framework registration | Actual package `ServiceProvider` |
| `core/console/commands/` | Native Artisan commands | Greet and resource publication commands |
| `contracts/` | Public interfaces and domain errors applications may depend on | Replaceable `Service` contract |
| `facades/` | Convenient container-backed public API | `facades.Skeleton()` |
| `config/` | Typed options, defaults, validation, and publishable configuration | `options.go` and `skeleton.go.stub` |
| `routes/` | Package route declarations | Explicitly enabled `/<prefix>/greet` route |
| `database/migrations/` | Versioned schema changes | Optional records table |
| `database/factories/`, `database/seeders/` | Factories and optional seed data | Documented extension locations |
| `resources/stubs/` | Editable package defaults that can be published | Embedded greeting template |
| `resources/views/`, `resources/frontend/`, `resources/assets/` | Server views, frontend source, and distributable assets | Documented frontend extension locations |
| `resources/publish/` | Other source templates copied into a consuming application | Customizable application provider |
| `setup/`, `internal/installation/` | Native installation, publication, and source synchronization | Existing installation workflow |
| `internal/` | Private implementation such as typed resolution and resource lookup | Container and resource adapters |
| `tests/` | Package unit, feature, process, and template-authoring tests | See the test layers below |
| `workbench/` | Consuming Goravel app and all of its tooling | Real HTTP, Artisan, SQLite, and package examples |

Directories containing only a README are extension locations. They do not claim to provide a frontend, factories, or seed data. The Go examples in `core/` are executable and exercised by tests.

Create reusable package files in the root module's directories above. Artisan commands run inside `workbench/` operate on that consuming application, so its generators create application examples there. Keep package-owned models, controllers, and services in the parent package's `core/` tree.

## Where components are registered

Placing a file in a directory does not register it. Goravel integration is explicit:

| Component | Registration or use |
| --- | --- |
| Package provider | Native `package:install` adds the root `ServiceProvider` to the consuming application. This thin entry point delegates to `core/providers/` while keeping the exact Go package identifier in Goravel's provider registry. Choose distinct Go package identifiers for packages used together. |
| Service implementation | Bind it in `ServiceProvider.Register` with `app.Singleton` or `app.Bind`. Keep contracts in `contracts/`. |
| Facade | Resolve the selected container binding. An app may wrap the package facade in its own `app/facades`. |
| Controllers and requests | Wire controllers in `routes/`; invoke form-request validation from the controller. |
| Package routes | `ServiceProvider.Boot` calls `routes.Register` when `routes.enabled` is true. Routes are disabled by default. |
| Middleware | Supply native `http.Middleware` implementations through route configuration or attach them in the route declaration. |
| Console commands | Register with `app.Commands` in provider `Boot`. |
| Models | Import and use them through the application's ORM. A directory scan does not register models. |
| Actions and queries | Construct them with dependencies, or bind them in `Register` when applications need to replace them. |
| Migrations | Use native migration registration. The installer selects the package or published application copy; execution is a separate Artisan operation. |
| Seeders | Opt into the host's seed registration or invoke them from its own seeders. Installation does not execute them. |
| Views and assets | Register a renderer/view path and publication group explicitly. See [frontend integration](FRONTEND.md). |

Goravel runs providers' `Register` methods before `Boot`. Use `Register` for dependency bindings and `Boot` for commands, routes, resources, and other framework integrations. A provider relationship orders dependencies that exist; it does not install a missing driver. See the [native provider documentation](https://www.goravel.dev/architecture-concepts/service-providers.html).

For a larger package, split registration into focused methods or helpers under `core/providers/`. Keep a single documented package entry point. If exposing additional native service providers, register them explicitly in the consuming app's provider list and declare their dependencies.

## Dependency direction

The root API delegates to `core/services`, `config`, and `core/providers`. Providers can load routes, and routes can use controllers. Controllers use the package facade or injected contracts. The facade resolves through `internal/container`, which depends on the contract rather than the root API.

This direction prevents the cycle that would occur if a package controller imported a facade that imported the provider's root package. Package implementation should import `contracts`, `config`, or the relevant implementation package directly. The root API is the consumer-facing convenience layer.

`ServiceProvider.Factory` is the existing customization hook for replacing the greeting service. A facade performs a current-container lookup each time; Goravel owns singleton caching. After replacing an already-resolved binding, refresh it with `app.Fresh(...)`. An alternative implementation must satisfy the same contract, and HTTP, Artisan, and facade calls then share that implementation.

## Configuration that can grow

The two configuration files have different jobs:

- `config/options.go` defines defaults, reads host values per key, and validates the resolved options. It does not overwrite the application's configuration.
- `config/skeleton.go.stub` becomes `config/skeleton.go` in the consuming app when published. It shows nested maps, environment-backed scalar values, and a typed middleware extension point.

Add a setting in both places and test it. Publishing a key alone does not make the service use it. Missing keys retain package defaults; explicit false and empty values remain explicit. A published file can use a fixed value or the application's `Config().Env(...)` method.

The greeting example exposes service behavior, input limits, commands, route enablement/prefix/middleware, and stub selection. A larger package can follow the same pattern for guards, connection names, cache stores, tenancy resolution, feature flags, route groups, or frontend URLs.

Use typed factories and contracts for behavior changes. Go cannot replace a compiled model, controller, or templ function by reading a class name from an environment variable. For example, a tenancy package can expose a `TenantResolver` contract and bind the application's implementation; a permissions package can expose a `PermissionStore` contract. Keep configuration for values and provider hooks for executable behavior.

When request-specific information is involved, pass context or construct request-scoped dependencies. Do not store the current user, guard, tenant, or database transaction in a shared singleton field. The example action and query accept a native `orm.Query`, so callers can supply their context-bound query or transaction.

## Package HTTP and workbench HTTP

The package owns its optional `/<prefix>/greet` endpoint, configured through `skeleton.routes.*`. Enabling it requires a native router in the consuming application. The workbench enables it and supplies the Gin driver.

The workbench also keeps its own `/skeleton` route and application controller/service/facade. This shows how a consuming application can use the package as a dependency. These are two distinct responsibilities: package routes ship to consumers; workbench routes demonstrate application integration.

The package controller resolves the configured service per request. Registering a route does not capture an old singleton implementation. Typed middleware from the application is attached to the package route group, and the example form request validates input through Goravel.

## Growing into a larger package

### Authentication and permissions

Group related operations under paths such as `core/actions/authentication/` and `core/queries/permissions/`. Put user/role/membership persistence in `core/models/`, guard and store abstractions in `contracts/`, request validation in `core/http/requests/`, and access checks in native middleware or the application's gate integration. Bind replaceable implementations in the package provider. Expose guard names, connection selection, route enablement, and feature switches through validated configuration.

The skeleton supplies the integration pattern; it does not implement authentication, authorization, or permissions. Add feature tests for each guard, role/permission rule, denial path, and any cross-tenant access boundary when those features are introduced.

### Tenancy

Separate tenant discovery, tenant context, connection selection, and data access. A resolver contract belongs in `contracts/`; domain operations belong in actions/services; scoped reads belong in queries; models and schema changes stay in their native directories. Choose explicit request/context handling instead of a process-global current tenant. Add tests for isolation, missing/invalid tenant selection, connection transitions, transactions, background jobs, and cleanup after errors.

### Documentation or another frontend package

Keep reusable frontend source and build output under `resources/`. Choose native Goravel views, compiled templ components, or Inertia based on the package's needs. Each choice has different publication and override rules. [Frontend integration](FRONTEND.md) explains those boundaries; [Inertia](INERTIA.md) includes the adapter's version-specific requirements and consuming-app page resolver.

## Test layers

| Location | Scope |
| --- | --- |
| `tests/unit/` | Public service behavior, configuration defaults/validation, and provider boundary behavior |
| Colocated private tests | Resource confinement, installation transforms, commands, route registration, and other internal implementation |
| `tests/feature/` | Native container/facade behavior and package provider identity |
| `tests/e2e/` | Separate consuming-module install/publish/override/uninstall and compiled-process acceptance |
| `workbench/*_test.go` | Real native HTTP, configured middleware, application services, ORM actions/queries, migrations, and published migration behavior |
| `tests/generation/` | Template-only renamed-package compilation and acceptance; removed after initialization |

Run `make verify` for the package and `make -C workbench verify` for the consuming application. A frontend-enabled package should add frontend unit/component tests and browser tests under its workbench. The base Go suite does not test optional Vue/React/templ builds or browser navigation. See [Testing](TESTING.md) for exact commands and coverage.
