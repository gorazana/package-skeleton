# Goravel Package Skeleton Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans for integration; independent generator/resource tasks may run in parallel under the same interfaces. Record results in `docs/IMPLEMENTATION_STATUS.md`.

**Goal:** Deliver a verified, configurable Goravel package template locally and in the authorized GitHub account.

**Architecture:** A thin native Goravel provider, typed example service and embedded resources; native setup/publish integration selects application overrides. A separate authoring command generates a new compilable package from a reviewed manifest.

**Tech Stack:** Go 1.25.0+, Goravel framework v1.18.0, Go testing, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-10-21-goravel-package-skeleton-design.md`

## Global Constraints

- Module: github.com/elcomware/goravel-package-skeleton; package: skeleton.
- Native Goravel lifecycle and publication; no PHP runtime emulation.
- Preserve application customizations; no automatic schema execution or destructive uninstall.
- Source under the user's requested laptop directory; GitHub template starts private.
- Core floor Go 1.25.0 and framework v1.18.0; optional Inertia has a separate documented floor.

## Review Focus

- Published Go provider imports and registrations must compile, including alias collisions.
- Partial overrides and explicit false/empty values must not be discarded.
- Generator destination collisions or symlinks must not overwrite unrelated files.
- Config/stub publication must preserve user edits, and resource read errors must not fall back silently.
- Published migrations must replace bundled registration without duplicate signatures or implicit execution.

## Task 1: Native service and resources

Files: `options.go`, `service.go`, `service_provider.go`, `contracts/service.go`, `internal/resources`, `commands`, native asset files and associated tests.

Interfaces: `Options`, `DefaultOptions() Options`, `LoadOptions(config.Config) (Options,error)`, `New(Options) (contracts.Service,error)`, `Resolve(foundation.Application) (contracts.Service,error)`; service contract `Greet(string) (string,error)`; resource loader `Read(name string) ([]byte,error)`.

- [ ] Write and observe failing tests for config precedence, runtime stub overrides and traversal/error behavior.
- [ ] Implement typed options, embedded default greeting and injected service.
- [ ] Bind through a native provider and exercise it in a real host subprocess.
- [ ] Verify Go tests and record evidence.

## Task 2: Native installation and publication

Files: `setup/setup.go`, `internal/installation`, `internal/metadata`, `commands/publish.go`, `resources/publish`, `database/migrations`, host integration fixtures.

Interfaces: setup delegates install/uninstall to native packages.Setup; installation helpers select files and produce Goravel modify.Apply operations; command publication delegates to native Artisan vendor:publish then rewires selected Go resources.

- [ ] Write failing host tests for idempotent install/uninstall and application provider selection.
- [ ] Implement modern/legacy provider wiring with explicit aliases and non-destructive uninstall.
- [ ] Add native publication groups and tests preserving edited resources.
- [ ] Test migration-enabled bundled fallback and published replacement; never run schema changes on publish.
- [ ] Verify full suite and record evidence.

## Task 3: Package configurator

Files owned by generator implementer: `cmd/configure`, `internal/scaffold`, `template.json`, `README.package.md`, `tests/generation`.

Interfaces: explicit flags `--module`, `--package`, `--output`, `--description`, `--author`, `--with-migrations`, `--dry-run`; metadata source `internal/metadata/metadata.go` contains `WithMigrations = false` and module/name constants. Generated output excludes authoring-only files.

- [ ] Write failing tests for metadata validation, new-destination output, dry run, collisions and symlink rejection.
- [ ] Implement manifest-limited staging, consistent replacements and structured result.
- [ ] Generate a new module with a different package name and run its suite.
- [ ] Verify with/without migration profiles and record evidence.

## Task 4: Documentation, delivery and review

Files: README, research guide, publication/extension/testing/release docs, CI, license, contribution and security guidance.

- [ ] Record researched versions, source links, actual framework differences and Inertia boundaries.
- [ ] Add CI with formatting, vet, tests/race, compatibility matrix and dependency updates.
- [ ] Independent code review; resolve material findings with regression tests.
- [ ] Verify exact final state in scratch and on the authorized laptop.
- [ ] Commit, create private GitHub template under elcomware, push and inspect CI.
- [ ] Report concrete results and any remaining runtime/CI limitations.

## Task 5: Real Goravel workbench (user addition)

Files owned by workbench implementer: `workbench/` only.

- [ ] Minimal native Goravel application with local package replace and official Gin/SQLite adapters.
- [ ] Artisan package development commands and HTTP greeting route consume the actual provider/service.
- [ ] Real HTTP, override and SQLite migration/rollback tests in isolated host processes.
- [ ] Generated package retains a runnable workbench; root verification runs both modules.
