# Native Goravel integrations and driver strategy

Gorazana packages should integrate through native Goravel facilities and **never install a second logging, authentication, cache, queue, or ORM stack by default**. Each consumer decides which first-party adapters and drivers it wants. See the [Goravel package guide](https://www.goravel.dev/digging-deeper/package-development.html) and [service container](https://www.goravel.dev/architecture-concepts/service-container.html).

## Capability decisions

| Capability | Native integration | Default policy | Optional variation |
| --- | --- | --- | --- |
| Config | `app.MakeConfig()`, framework config contract | native | publish per-key config overrides |
| Logging | `app.MakeLog()`, framework log contract | host-owned | host log channel/driver, injected logger |
| Cache | `app.MakeCache()`, framework cache contract | host-owned | Redis, memory, database or host-selected driver |
| Authentication | `app.MakeAuth()`, framework auth contract | host-owned | guard/provider chosen by application |
| Authorization | `app.MakeGate()`, framework Gate contract | host-owned | custom policy/tenant resolver supplied by application |
| Persistence | `app.MakeOrm()`, native migrations/transactions | host-owned | SQLite/PostgreSQL and selected database driver |
| Events | `app.MakeEvent()`, native event contracts | host-owned | listeners chosen by application |
| Queues | `app.MakeQueue()`, native queue contracts | host-owned | sync/database/Redis and optional adapters |
| Files | `app.MakeStorage()`, filesystem contract | host-owned | local/S3 and other configured disks |
| Scheduling | `app.MakeSchedule()` | host-owned | optional schedule hooks |
| Email | `app.MakeMail()` | host-owned | host-selected transport |
| Validation | `app.MakeValidation()` | native | host request validators |
| HTTP | `app.MakeRoute()` | opt-in | native router adapter |
| Password/crypto | `app.MakeHash()`, `app.MakeCrypt()` | native | host-selected drivers |

**No eager resolution at registration time.** The native provider should bind lazy factories through `app.Singleton(...)` and resolve optional dependencies when an operation requires them. A package that does not use queues must not require a queue provider. Missing required capabilities should fail with a clear error at the feature boundary, not silently fall back to unsafe mock implementations.

The baseline skeleton already supports application customization using its `ServiceProvider.Factory` hook, which receives the `foundation.Application` and typed options. An application can therefore resolve `app.MakeCache()`, `app.MakeLog()`, `app.MakeAuth()`, etc., inside its factory or inject mocks in unit tests. This is **actual existing behavior**, unlike future profile-specific source generation.

## Package family examples

- `defender`: authorization and request protection; native middleware/validation/logging/cache where supported; configurable authentication and policy bindings, with explicit fail-closed behavior.
- `tenancy`: native ORM migrations, request scope and authorization; selected tenant resolution/storage drivers, never a global tenant variable.
- `media`: native storage and queue contracts; configurable disks, processors, optional background processing.
- `notifications`: native mail/events/queue; transport adapters; opt-in persistence only.
- `billing`: ORM transactions, events, replay-proof idempotency; payment provider adapters are separate and do not replace Goravel transactions.
- `admin`: native provider and route integration with optional Vue/Inertia adapter; no UI dependency for backend-only users.
- `ai`: evaluate Goravel 1.18's first-party AI SDK before building a redundant provider layer.

## Install and publishing

The current `package:install` setup is Goravel-native. The current `<package>:publish` is a wrapper over `vendor:publish`, with config, provider, stubs and migration tags. The proposed ownership ledger is a **read-only planner** at present; its safe decisions are not yet enforced as a transactional install/publish upgrade process. `--force` remains an explicit overwrite operation. Database migrations are never executed by publishing.

## Verification matrix (required before a profile becomes supported)

- Native service provider boot without optional features
- Native/fake/custom contract wiring for enabled features
- No unregistered cross-tenant access
- SQLite and PostgreSQL transactions and migrations where database-backed
- Offline/local mode and external provider failures where supported
- Versioned generated package upgrades, application edits and safe uninstall
- Consumers using alternative Goravel adapters and nondefault host configurations
- Go compiler/race checks plus optional frontend build/browser tests

**Compatibility:** The current skeleton uses Go 1.25+ and Goravel 1.18. Verify capability availability against the exact framework version and don't promise every driver for every Goravel release.
