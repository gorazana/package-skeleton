# Goravel package foundation

Research snapshot: 21 October 2026. This record explains the decisions behind this
template and gives future package work a source trail. It is a package development
reference, not a claim to cover every Goravel subsystem or every future release.

## Framework baseline

The implementation targets Goravel **v1.18.0**, Go language **1.25.0**, and the
framework's native package lifecycle. Goravel's published support table lists
v1.18 as the current stable line and v1.19 as planned. The framework's v1.18.0
`go.mod` declares Go 1.25.0 and recommends the Go 1.26.4 toolchain. A toolchain
recommendation is different from a minimum language version; this repository
checks its declared minimum separately in CI.

Primary references:

- [Goravel package development](https://www.goravel.dev/digging-deeper/package-development.html)
- [Goravel release notes and support policy](https://www.goravel.dev/prologue/releases.html)
- [Framework v1.18.0 source](https://github.com/goravel/framework/tree/v1.18.0)
- [Framework v1.18.0 go.mod](https://github.com/goravel/framework/blob/v1.18.0/go.mod)

The inspected framework tag resolves to
`a554ced468cada50a269780692a0491e5f9e3a11`. Source links use the release tag so
readers do not accidentally combine new `master` APIs with the pinned package.

## What makes this a Goravel package

A Go module alone is insufficient. The useful integration surface includes:

| Concern | Native framework entry point | Template behavior |
| --- | --- | --- |
| Lifecycle | `ServiceProvider.Register` and `Boot` | Bind an overridable service; register commands and publication mappings. |
| Dependency order | Provider `Relationship` | Declare the config dependency and exposed binding. |
| Application services | Application container and contracts | Resolve through `Application.Make`; expose a typed service interface. |
| Configuration | Goravel config facade/service | Read each option with a bundled default; preserve explicit false and empty values. |
| Installation | `packages.Setup(os.Args)` | Native setup entry point for install and uninstall. |
| Source registration | `packages/modify` helpers | Wire one selected provider and optional migration into the app. |
| Publishing | `Application.Publishes` and `vendor:publish` | Native resource groups, wrapped with preflight and output checks. |
| CLI | `console.Command` | Goravel Artisan commands, including native flags and error propagation. |
| Migrations | `schema.Migration` and native migration registration | Runnable Up/Down example with explicit opt-in. |
| Development app | `foundation.Setup` plus Gin and SQLite drivers | Separate workbench module, linked to the package under development. |

[Provider documentation](https://www.goravel.dev/architecture-concepts/service-providers.html)
and [package documentation](https://www.goravel.dev/digging-deeper/package-development.html)
describe the framework lifecycle. The package's exported contract and constructor
injection make the example replaceable without adding a second container or a
second configuration system.

Provider relationships order declared dependencies. They do not download or
install another package. Future extensions should declare their real dependencies
and document any required installation steps.

## Published resource precedence in a compiled language

The requested rule is application override first, bundled fallback. Its mechanism
depends on the kind of resource:

| Resource | How application precedence works | When changes take effect |
| --- | --- | --- |
| Configuration | The application's Go config supplies values; the typed options loader fills missing keys. | After recompilation. |
| Service provider | Setup selects the published provider when present and validates its type; otherwise it registers the package provider. | After synchronization and recompilation. |
| Migration | Setup selects one application or bundled migration type when opted in. | After synchronization/recompilation; database changes require a separate migration command. |
| Text stub | The loader checks the configured application directory per file, then reads the embedded fallback. | At the next read, without recompiling. |

Go does not dynamically import a newly published `.go` file into an already
running process. Publishing source and activating it are distinct operations.
The package command performs source synchronization and explains the rebuild
requirement. It never silently runs database migrations.

A missing text override falls back. A present but unreadable, malformed, or
inappropriate override is an error: silently ignoring it would conceal an
application owner's mistake. Stub paths are checked and application reads are
confined using Go's `os.OpenRoot` facilities.

Publishing skips existing application files by default. `--force` is the explicit
overwrite choice. Uninstall removes package registrations but retains published
files and database data, because those belong to the application.

## Framework behavior checked in source

Several implementation details justify the tests and safeguards in this template.
These are observations about v1.18.0, not universal promises about future versions.

### Modern and legacy application layouts

Modern applications use `foundation.Setup()` with provider and migration callback
functions. Native `modify.RegisterProvider`/`UnregisterProvider` support source
updates. Older applications keep providers under `config/app.go`; the relevant
legacy matcher is `ProvidersInConfig()`.

The template preflights the supported source layout. It accepts supported
canonical forms, preserves unrelated registrations, and rejects ambiguous custom
source shapes with an actionable error instead of guessing at an edit. New
examples use the modern layout. Legacy provider support does not imply modern
migration automation is available in every older application.

Source:
[packages/modify](https://github.com/goravel/framework/tree/v1.18.0/packages/modify)
and [packages/match](https://github.com/goravel/framework/tree/v1.18.0/packages/match).

### Aliases and idempotency

Native source helpers can insert imports and provider expressions, but an existing
import may use a different alias. Source inspection therefore resolves existing
aliases and checks conflicts before mutation. Installation is tested twice to
verify it does not accumulate duplicate registrations. Published and bundled
versions of the same example must never both be registered.

### Native command output is not sufficient evidence

Some native setup and publication paths can print a failure while returning a
successful command result. Setup's force mode can also suppress operation errors.
The template rejects force on its setup entry point, preserves nonzero errors,
and checks expected publication bytes and registration results. Publication's
separate `--force` flag remains available for the deliberate overwrite case.

Source:
[framework packages](https://github.com/goravel/framework/tree/v1.18.0/packages)
and [console commands](https://github.com/goravel/framework/tree/v1.18.0/console/commands).

### Framework globals affect test isolation

`foundation.NewApplication()` returns framework global application state. A fresh
container alone also does not guarantee that a factory receives an isolated
application, because native container resolution uses framework application
state. Accordingly, full application scenarios run in separate processes.
Narrow adapters are used only for small unit boundaries, not as evidence that a
real Goravel application boots.

Source:
[framework foundation](https://github.com/goravel/framework/tree/v1.18.0/foundation)
and [testing documentation](https://www.goravel.dev/testing/getting-started.html).

### Production boot must not require the source checkout

Provider boot records native publication mappings, but does not read `go.mod` or
parse the application's Go source. Only development operations such as install
and publish require source and a Go toolchain. The integration suite runs a
compiled application from an empty directory to check this distinction.

## Laravel and Spatie patterns adopted

Laravel's package documentation, its official package skeleton, Spatie's skeleton,
and `laravel-package-tools` are useful references for developer experience. The
implementation uses their design ideas through Goravel's own APIs.

| Pattern | Adaptation here |
| --- | --- |
| Service provider as package entry point | Native Goravel provider lifecycle and relationship declaration. |
| Publishable config and resources | Native Goravel publication groups and application-owned files. |
| Optional features | Migration opt-in; commands configurable; additional integrations added when a real package needs them. |
| Package configurator | Manifest-driven, out-of-place Go generator with a dry run and namespace transformation. |
| Testbench/workbench | Actual minimal Goravel application with a local module replacement, HTTP routes, Artisan, and SQLite. |
| Consistent package maintenance | CI, contribution/security notes, changelog and release guidance. |

PHP's runtime loading, Composer discovery, PSR autoloading and Laravel's facade
mechanics do not transfer directly to Go. This template does not imitate them
with a parallel framework. Source registration and recompilation make the
equivalent Goravel behavior explicit.

Primary references inspected:

- [Laravel 13 package development](https://laravel.com/docs/13.x/packages)
- [Laravel package skeleton](https://github.com/laravel/package-skeleton),
  snapshot `794492f1d394a267c405a263c29d1d8f20b660c5`
- [Spatie Laravel package skeleton](https://github.com/spatie/package-skeleton-laravel),
  snapshot `c7c26c4ec47db547e037e2bf4b93b56803a5208f`
- [Spatie Laravel package tools](https://github.com/spatie/laravel-package-tools),
  v1.93.3, snapshot `7aeef26bd8d4909bec744dbf47aee7d1395588c1`

The source snapshots also show why an upstream skeleton should not be copied
uncritically: generated installation commands, exit-status handling and language
version matrices still need to be verified for the new environment.

## Workbench architecture

`workbench/` is a nested Go module. It directly requires the same framework line,
the native Gin and SQLite packages, and the package being developed. A local
`replace` directive points the package dependency to `..`.

The development app contains real configuration, bootstrapping, provider
registration, routes and Artisan entry points. Package edits are immediately
available to its next Go build. HTTP tests exercise the registered route, and
migration tests use a temporary SQLite database in an isolated process. The
workbench does not become a transitive runtime dependency of a consuming app.

This is the initial workbench implementation requested for the skeleton. A
separate `github.com/elcomware/goravel-workbench` could later extract repeated
test-host utilities after more than one package needs them. No unverified
external workbench package is required or automatically installed.

See [the workbench guide](../../workbench/README.md) and
[test guide](../TESTING.md) for actual commands and boundaries.

## Goravel Inertia boundary

The stable **goravel/inertia v1.18.0** tag resolves to
`bbd2b5d8305c0a0bfaf3395ac95b892332104969`. Its Go package name is
`goravelinertia`, and it exposes its package facade under
`github.com/goravel/inertia/facades`. Its source declares Go 1.26.1 and framework
v1.18.0. Current `master` differs in package naming and facade-generation behavior,
so examples must stay on one version's API.

The native package install adds the provider. Frontend setup is a separate
`inertia:install` action that scaffolds application resources. It is too broad to
run automatically from a general package template; the application's existing
frontend and routing must be considered first.

Inspected frontend dependencies also require checking the actual Vite plugin
Node engines rather than assuming a README's older Node recommendation. The
versioned dependency set uses Inertia v3 clients and requires a compatible Node
line (the Vite plugins specify Node `^20.19.0 || >=22.12.0`).

Source: [Inertia v1.18.0](https://github.com/goravel/inertia/tree/v1.18.0).
See [the optional Inertia guide](../INERTIA.md). This skeleton's default workbench
does not install a frontend or claim browser/SSR validation.

## Applying this foundation to future packages

Start from an actual capability and define its service contracts, configuration
surface, provider dependencies and owned resources. Use application overrides
where users need control, and validate incomplete or conflicting configuration
early. Register routes, commands, events, listeners, jobs, schedules, validation
rules or storage integrations through the corresponding Goravel facilities when
the feature needs them.

Each new behavior should have a focused test and a representative real workbench
scenario. Verify both the bundled default and the application override. Expand
the compatibility matrix only when that compatibility is implemented and tested.
