# Implementation status

Plans: initial native package implementation and [package experience revision](superpowers/plans/2026-10-22-package-experience.md).

## Decisions

- 2026-10-21: Canonical module is github.com/elcomware/goravel-package-skeleton.
- 2026-10-21: Native Goravel integration and published application overrides are core requirements.
- 2026-10-21: A minimal real Goravel workbench is included as a nested consuming module, with native HTTP/SQLite verification and a local replace directive.
- 2026-10-21: NewApplication and container callbacks in Goravel use process-global state; full integration tests use fresh processes rather than claiming in-process isolation.
- 2026-10-21: The primary setup flow is an interactive in-place initializer, with explicit template cleanup and an optional separate-directory mode for scripts.
- 2026-10-21: Workbench setup and serving use a single command that owns dependency preparation, environment creation and missing-key initialization.
- 2026-10-21: Workbench `serve` prepares pinned Air tooling and automatically rebuilds package and application edits. `serve --no-watch` retains one-time compilation and serving.

## Tasks

- Task 1: native provider, public service contract, configuration and overrides implemented and tested.
- Task 2: native setup, publication, provider/migration selection and preservation implemented and tested.
- Task 3: safe generator implemented; ordinary and migration-enabled /v2 generated packages pass their own native host/workbench checks.
- Task 4: repository documentation, maintenance files, CI and independent review complete.
- Task 5: real Goravel workbench implemented, with HTTP, SQLite and published migration override verification.
- Task 6: interactive in-place initialization implemented, with editable defaults, explicit cleanup, rollback and generated-package acceptance checks.
- Task 7: one-command workbench setup and serving implemented, with native key generation, environment preservation, a conventional sample controller and real container/Artisan verification.

Package verification uses `make verify`; application verification uses `make -C workbench verify`. A fresh in-place generated package also passed terminal initialization, first-run HTTP serving, interruption and repeat-setup checks. Private repositories use local verification by default; hosted test jobs require `ENABLE_HOSTED_CI=true`. Public repositories run hosted test jobs by default. The [release guide](RELEASING.md) explains how to retain local verification evidence when hosted jobs are skipped.

The experience revision adds owner/repository prompts, short confirmation choices, package and application facades, and workbench-owned commands and CI checks. Package implementation now follows a `core/` structure with providers, services, models, actions, queries, console commands, and native HTTP components. Configuration, routes, migrations, and editable resources have their own conventional locations. Unit, native feature, process acceptance, and workbench tests demonstrate registration and application overrides. Frontend directories and guides describe optional native views, templ, and Inertia integration; those optional profiles are not implemented or browser-tested by the base template.

See [VERIFICATION.md](VERIFICATION.md) for the current local verification record.
Release history is recorded in [CHANGELOG.md](../CHANGELOG.md) and explicit Git tags. Generated packages start with their own empty Unreleased changelog; they do not inherit the skeleton's release history.
