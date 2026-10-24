# Coverage baseline — 24 October 2026

**Measured environment:** Linux amd64, Go 1.26.0, package-skeleton main at `2548482` plus coverage tooling. Source execution used `-coverpkg=./... -count=1 -covermode=atomic` and figures were cross-checked against `go tool cover -func`.

| Go module | Covered / total statements | Measured coverage | Minimum CI floor |
| --- | ---: | ---: | ---: |
| Root skeleton | 2,585 / 3,685 | **70.15%** | **69.15%** |
| Nested Goravel workbench | See workbench report | **75.20%** | **74.20%** |

The independent baselines are `.coverage-baseline.json` and `.coverage-workbench-baseline.json`. They allow one percentage point below the measurement and **are not copied into generated packages**.

## Areas for focused tests

The root profile reports ten files with zero executed statements, including application adoption commands, sample HTTP controllers/middleware/requests, migration and model examples, terminal theme code and the setup command. Those paths can be exercised in child processes or the workbench outside the root instrumentation. Zero in this profile does **not** prove the code was never tested.

`cmd/configure/experience.go` and native provider implementations have comparatively low root coverage. Prioritize meaningful negative paths, permission boundaries, and rollback scenarios, not empty tests written solely to increase a percentage.

## Reproduction

`make coverage-all` generates HTML, Markdown, JSON and Go coverprofile reports for root and workbench as separate modules. `make verify` runs race-enabled tests and integration checks. Only configured hosted or trusted self-hosted CI executes the coverage jobs for private repositories; no skipped job is treated as evidence of passing tests.

These measurements are not a security certification or verification of Windows, macOS, minimum Go versions, external providers, all database engines, or optional frontend browser workflows.
