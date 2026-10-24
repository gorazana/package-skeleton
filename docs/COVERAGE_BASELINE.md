# Coverage baseline (skeleton only)

**Measured:** 24 October 2026 on commit `409759e`, Linux amd64, Go 1.26.0, with `make coverage-all`. That runs `-coverpkg=./... -covermode=atomic -count=1` and cross-checks every total against `go tool cover -func`. This file, the baselines and `docs/development/` are removed from generated packages: each package records its own baseline.

| Go module | Measurement | Covered / total | Coverage | Regression floor | Target |
| --- | --- | ---: | ---: | ---: | ---: |
| Root skeleton | unit + consumer integration + real PTY sessions | 3,516 / 3,812 | **92.24%** | 91.24% | 95% |
| Nested Goravel workbench | workbench tests, including re-executed scenario processes | 320 / 372 | **86.02%** | 85.02% | 95% |

Starting point on the same toolchain: root 70.15% (2,585 / 3,685; 10 files with zero coverage) and workbench 75.00% (279 / 372; 10 files with zero coverage). Root now has **no** file with zero coverage. The workbench has one, `workbench/main.go`, a two-statement entry point.

The 95% target is **not yet reached**. The remaining root statements are listed in [the implementation ledger](development/COVERAGE_IMPLEMENTATION_LEDGER.md#remaining-gaps-why-and-what-would-close-them). Nearly all are checks after real system calls (rename, write, sync, mkdir) that run only when the kernel itself refuses, plus entry points and a branch that exists only in application-owned generated packages. They were left uncovered rather than inflated.

## By package (root module)

| Package | Covered / total | Coverage |
| --- | ---: | ---: |
| `cmd/configure` | 579 / 615 | 94.15% |
| `core/console/commands` | 153 / 162 | 94.44% |
| `core/http/*`, `core/actions`, `core/queries`, `core/models`, `database/migrations`, `routes`, `facades`, `internal/resources`, `internal/metadata` | all statements | 100% |
| `core/providers` | 24 / 26 | 92.31% |
| `core/services` | 17 / 20 | 85.00% |
| `internal/container` | 11 / 14 | 78.57% |
| `internal/installation` | 875 / 971 | 90.11% |
| `internal/ownership` | 385 / 420 | 91.67% |
| `internal/scaffold` | 1,000 / 1,098 | 91.07% |
| `internal/terminal` | 303 / 306 | 99.02% |
| `setup` | 21 / 31 | 67.74% |

The complete reports from that run are in [`development/evidence/`](development/evidence/).

## What this does not certify

It does not certify Windows or macOS execution (they cross-compile here, and the CI matrix runs them), MySQL or SQL Server, permission-denied behaviour (the measurement ran as root), or a security review. PostgreSQL 16.15 was verified locally with `TestWorkbenchPostgreSQL`, and CI runs it against `postgres:16`.

## Reproduce

```sh
make coverage-all     # writes coverage/*.html, *.md, *.json, *.out and gates both scopes
make coverage-check   # re-check the last reports against .coverage-baseline.json and .coverage-workbench-baseline.json
```
