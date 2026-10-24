# Changelog

## Unreleased

### Added

- Seven package families with 19 supported family/delivery combinations and independent HTTP, database and business-command component selection.
- Native Goravel capability selection from the framework registry, retaining host-owned logging, cache, authentication, queue, storage and database implementations.
- Author and consumer terminal interfaces with searchable checkboxes, rich/plain modes, accessibility, colour controls, validated previews and cancellation.
- Selective resource publication, provenance-aware updates, recoverable source transactions and complete application-owned local-module adoption.
- Shared GitHub community templates, configurable CI, semantic-version guards and exact-commit release publication with atomic tag creation.

### Changed

- Canonical module and repository identity is now `github.com/gorazana/package-skeleton`; the workbench and tools retain independent module boundaries.
- Generated package tests exercise real Goravel consumers, optional components, SQLite migrations and source ownership rather than declaring unsupported profiles available.

### Fixed

- Publication metadata/fixture compatibility, whitespace-sensitive assertions, disabled-route detection and large terminal-menu clipping.
- Custom database-only workbench fixtures now use Goravel's supported `migrate` and `migrate:rollback` calls without an unsupported force flag.
- Full consumer suites have explicit resource and timeout limits; release publication refuses a pre-existing or concurrently created version tag.

## 0.2.0 — 2026-10-22

- Move reusable package implementation from `app/` to `core/`, including generated packages, imports, examples and documentation.
- Preserve native consuming-application and workbench `app/` paths, provider identity and publication behavior.
- Add generation coverage for the implementation/application boundary. This changes direct implementation import paths; see [upgrading](docs/UPGRADING.md).
- Preserve configured provider fields, callbacks and comments during repeated installation and publication. Reject conflicting or unrepresentable provider replacements before changing application source.

## 0.1.1 — 2026-10-22

- Verify generated module archives through an isolated proxy and Goravel's native package installer, including provider registration, runtime imports and execution outside the source tree.
- Retain a dependency boundary check in generated packages so workbench and Air tools remain outside the consuming application.
- Explain source archives, framework dependency downloads and compiled application dependencies separately.
- Keep local verification independent of GitHub Actions; private hosted CI now requires `ENABLE_HOSTED_CI=true`.

## 0.1.0 — 2026-10-22

- Native Goravel 1.18 extension skeleton with configurable provider/service integration.
- Named publication groups, application resource precedence and non-destructive removal of registrations.
- A safe package authoring CLI and a real Goravel development workbench.
- Interactive package initialization with editable defaults, a review step, optional terminal color and in-place template cleanup.
- One-command workbench setup and serving with dependency preparation, environment creation and preservation of existing application keys.
- A conventional workbench controller using the registered package service, with native container and Artisan examples verified alongside HTTP and SQLite behavior.
- Generic public-facing setup instructions, with GitHub template creation and optional separate-directory generation.
- Owner-first initialization with derived module paths, optional flag prefills, `--yes` automation, and `y/N/e` confirmation.
- A package facade and an application facade, provider, service, controller, and SQLite ORM model in the workbench.
- Workbench commands and verification isolated in `workbench/`; package Artisan commands organized under `app/console/commands/`.
- Concise generic READMEs for the template, generated package, and workbench, with separate repository and Go package identities.
- Reproducible package, generation, host and workbench verification.
- Package implementation organized under `app/` with a thin root API, typed `config/`, explicit `routes/`, package-owned ORM model/actions/queries, and opt-in native HTTP components.
- Editable configuration and bundled stubs organized in `config/` and `resources/`, with environment-backed scalar settings and typed route middleware.
- Separate unit, feature, native end-to-end, and workbench tests; architecture and frontend guides for larger packages.
- Exact root provider identities and distinct published provider names for generated identifiers containing underscores; invalid nil middleware is rejected during configuration.
- Automatic Air rebuilds for package and workbench changes through the existing `serve` command, with pinned Go 1.25-compatible development tooling, compile-error recovery, and `serve --no-watch` for a single run.
