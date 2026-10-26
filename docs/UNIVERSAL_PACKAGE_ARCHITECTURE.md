# Configurable package architecture

The skeleton has separate authoring, runtime and application-ownership responsibilities. A family is a preset; delivery does not imply a frontend or database. The generator resolves explicit component selections and emits their dependency-complete source, not all possible folders.

## Independent decisions

- Family: library, framework integration, API, domain, admin backend, adapter or developer tool.
- Delivery: embedded dependency, selectively publishable hybrid, or application-owned local module.
- Business components: HTTP, database examples and business commands; absent components have no dangling package imports.
- Native host contracts: configuration/log/cache/auth/gate/ORM/events/queue/storage/schedule/mail/validation/route/hash/crypt. The application supplies implementations and drivers.
- Publication policy: configuration, provider, stubs and migrations individually enabled. Execution of schema changes is never implied.
- Source ownership: optional explicit adoption for managed packages, mandatory for application-owned delivery.

The plain library profile is intentionally framework-free and embedded only. The six framework profiles support three delivery modes, giving 19 tested generation combinations. The admin profile provides backend structure and frontend extension points, not a prebuilt admin application.

## Directory contracts

`package.go` and `skeleton_service_provider.go` expose the small native integration API. Public interfaces live in `contracts/`; `config/` contains typed defaults. Implementation uses `core/services`, `core/actions`, `core/queries`, `core/models`, `core/http`, `core/providers` and `core/console` as relevant. Database examples use `database/migrations`, `seeders` and `factories`. Assets live in `resources/`, opt-in package routes in `routes/`.

The nested `workbench/` is an ordinary consuming Goravel application; it is not the package runtime. Its Go module and Air tool module are excluded from the consumer module ZIP. Package tests, documentation and native setup/publication assets remain in that ZIP.

Authoring-only `cmd/configure`, `internal/scaffold`, `template.json` and generation fixtures are removed from generated packages. `package.gorazana.json` is the output capability declaration, not an executable plugin loader. Go source changes always require rebuilding.

## Runtime customization

The root provider preserves exact package identity while delegating implementation to `core/providers`. Its lazy factory receives the native application and validated typed options. Consumers can inject an alternative contract implementation without replacing the framework. Configuration values merge per key; resource lookup prefers a host override per file and falls back to bundled data.

Native provider relationships express chosen dependencies without installing drivers. Authentication and tenant boundaries belong to the relevant package implementation; a skeleton's selection checkbox does not implement an authentication or tenant-security feature.

## Source lifecycle

Native registration modifiers operate on staged application sources. The ownership layer checks expected before-images, serializes writes with an exclusive lock, journals the operation and applies guarded changes. Resource hashes distinguish unmodified upstream files from application changes. An upgrade cannot reclaim application-owned files, even when their bytes happen to match.

Complete adoption copies runtime source into a local Go module inside the host and records a module replacement. This retains native import and setup contracts, isolates the adopted source, and gives the application responsibility for future merges. Uninstall preserves user source and data. See PUBLISHING.md for recovery and concurrency limits.

## Extension boundaries

Frontend adapters, external service transports, additional database drivers and future package-specific workflows can be added behind the native contracts. They require their own runnable examples and acceptance evidence; they are not claimed as implemented by this template. The universal foundation is the extensible generation, lifecycle, terminal, workbench and release infrastructure, not an implementation of every future Gorazana business package.
