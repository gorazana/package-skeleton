# Gorazana Package Skeleton — universal package architecture (v2 design)

**Status: implementation design; not a claim of delivered functionality.** Preserve the Goravel-native skeleton while expanding it into a configurable package factory. The package developer chooses **a family**, **runtime ownership**, **installation strategy**, and **individual resources**. None of these choices should be inferred solely from a package name.

## Independent axes

1. **Family**: library, framework integration, API, admin UI, domain, infrastructure adapter, developer tool.
2. **Runtime ownership**: embedded (Go dependency), hybrid (embedded core with optional publish), or application-owned (generated/exported source).
3. **Components**: provider, facade, contracts, configuration, migrations, seeders, factories, models, actions, queries, services, middleware, routes, controllers, requests, jobs, events, commands, policies, resources, stubs, translations, views, frontend, tests.
4. **Install lifecycle**: dependency only; native register/install; publish resources; generate source; uninstall; upgrade; recover.
5. **Target capabilities**: persistent database or stateless, SQLite/PostgreSQL and optional drivers; hosted services or fully offline; backend-only or optional Vue/Inertia/Tailwind UI.

## Developer-facing package declaration

A versioned `package.gorazana.json` should be generated **and** interpreted by tooling with explicit ownership and compatibility rules:

```json
{
  "schema": 1,
  "name": "media",
  "module": "github.com/gorazana/media",
  "family": "domain",
  "delivery": "hybrid",
  "components": {
    "provider": "embedded",
    "config": "publishable",
    "migrations": "publishable",
    "stubs": "publishable",
    "http": "embedded",
    "frontend": "disabled"
  },
  "install": { "registration": "opt-in", "conflict": "abort", "uninstall": "preserve-user-files" }
}
```

This is a **target contract**. Existing generator/runtime does not yet consume this schema. Never generate a file that claims the app supports an unimplemented installer.

## Directory responsibilities

```text
package/
  go.mod                         # clean public Go module
  package.go                     # small public integration API
  service_provider.go            # native Goravel provider
  contracts/                     # public interfaces
  config/                        # defaults
  core/
    actions/ queries/ services/ models/
    providers/ http/ console/ jobs/ events/ policies/
  database/
    migrations/ seeders/ factories/
  routes/                        # opt-in package routes
  resources/
    stubs/ views/ translations/ frontend/ assets/
  setup/                         # native registration
  internal/
    installation/                # publish, sync, provenance and undo
    metadata/                    # generated versioned package facts
    resources/                   # embedded package assets
  workbench/                     # nested consuming Goravel application
  tests/                         # unit, feature, install and E2E
  docs/                           # package-specific contract, operation, upgrade
```

This **does not** mean every generated package needs every folder. The generator chooses a safe, dependency-correct subset. The host-owned installation mode emits ordinary Goravel/Laravel-style application folders: `app/`, `http/`, `database/`, `routes/`, `resources/`, `tests/`.

## Publish and source ownership

For each component mark:
- **embedded**: stays in compiled package, versioned by Go module;
- **publishable**: initial bundled default; application may override without an upgrade overwriting user changes;
- **application-owned**: copied into a host source tree, then owned by that host;
- **disabled**: absent, with no imports/references to nonexistent capabilities.

A manifest must capture target path, source template hash, installed hash, group, package version, merge ownership, and registered integration. Dry-run must calculate exact writes/conflicts. Updates must be non-destructive; conflicts abort unless an explicit policy is selected. Uninstall must not remove user-modified files.

## Compatibility rules

- Embedded-only and hybrid modes must never automatically copy application-owned source.
- Application-owned source cannot be silently updated by `go get`.
- Database migration ownership, driver availability, rollback, naming collisions and provenance are first-class.
- Frontend is optional. UI packages must be able to run backend-only without Node in production.
- Go source is compiled, never hot-loaded as a plugin.
- Goravel native provider/route/ORM/cache/queue facilities are preferred to custom shims.
- Do not overload one flag (`--with-migrations`) to imply migrations are enabled, published and executed: these are separate choices.
- Package scaffolding and installation are two distinct operations.

## Implementation stages

- **A identity migration:** relocate module to `github.com/gorazana/package-skeleton`; rewrite source/fixture/docs imports; verify.
- **B declarative schema:** typed manifest, strict validation and profiles per family.
- **C selective generator:** generate dependency-complete source by selected components and delivery; test full matrix.
- **D installer:** opt-in registration/publishing/application-owned export with dry-run, ownership tracking and rollback.
- **E frontend adapters:** independent Vue/Inertia build and verification, opt-in.
- **F acceptance:** instantiate one sample for each family, test installation into fresh Goravel apps; Go 1.25+, SQLite, PostgreSQL, operating systems and build verification.

Do not mark family or delivery combinations production-ready until all relevant tests, consumer installation and upgrading are green. Defender and Tenancy remain under elcomware and are outside this migration.
