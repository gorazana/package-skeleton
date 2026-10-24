# Go statement coverage — root module

**Statement coverage:** 92.24% (3516 / 3812 statements)

## Scope and environment

| Item | Value |
| --- | --- |
| Module | `github.com/gorazana/package-skeleton` |
| Commit | `409759ea0123` |
| Go version | `go1.26.0` |
| Platform | `linux/amd64` |
| Mode | `atomic` |
| Command | `make coverage` |
| Generated at | `2026-10-24T23:26:27Z` |

## Test suites in this measurement

| Suite | Status |
| --- | --- |
| unit and feature tests (go test ./...) | passed; included |
| consumer integration (tests/e2e, real setup binary and Goravel host) | passed; included |
| real pseudo-terminal sessions (scripts/ci/terminal_smoke.py) | passed; included |
| workbench consumer | separate scope (make coverage-workbench); not included |

## Baseline and gate

Measured baseline 70.15%; regression floor 69.15%; target —.
Gate result: **pass — coverage gate passed: 92.24% >= required 69.15% (2.76 points below the 95% target)**.
Cross-check with `go tool cover -func`: 92.2% (agrees).

## Packages

| Package | Covered | Coverage |
| --- | ---: | ---: |
| `github.com/gorazana/package-skeleton` | 7 / 7 | 100.00% |
| `github.com/gorazana/package-skeleton/cmd/configure` | 579 / 615 | 94.15% |
| `github.com/gorazana/package-skeleton/config` | 40 / 41 | 97.56% |
| `github.com/gorazana/package-skeleton/core/actions` | 10 / 10 | 100.00% |
| `github.com/gorazana/package-skeleton/core/console/commands` | 153 / 162 | 94.44% |
| `github.com/gorazana/package-skeleton/core/http/controllers` | 14 / 14 | 100.00% |
| `github.com/gorazana/package-skeleton/core/http/middleware` | 6 / 6 | 100.00% |
| `github.com/gorazana/package-skeleton/core/http/requests` | 9 / 9 | 100.00% |
| `github.com/gorazana/package-skeleton/core/models` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/core/providers` | 24 / 26 | 92.31% |
| `github.com/gorazana/package-skeleton/core/queries` | 7 / 7 | 100.00% |
| `github.com/gorazana/package-skeleton/core/services` | 17 / 20 | 85.00% |
| `github.com/gorazana/package-skeleton/database/migrations` | 6 / 6 | 100.00% |
| `github.com/gorazana/package-skeleton/facades` | 4 / 4 | 100.00% |
| `github.com/gorazana/package-skeleton/internal/container` | 11 / 14 | 78.57% |
| `github.com/gorazana/package-skeleton/internal/installation` | 875 / 971 | 90.11% |
| `github.com/gorazana/package-skeleton/internal/metadata` | 6 / 6 | 100.00% |
| `github.com/gorazana/package-skeleton/internal/ownership` | 385 / 420 | 91.67% |
| `github.com/gorazana/package-skeleton/internal/resources` | 16 / 16 | 100.00% |
| `github.com/gorazana/package-skeleton/internal/scaffold` | 1000 / 1098 | 91.07% |
| `github.com/gorazana/package-skeleton/internal/terminal` | 303 / 306 | 99.02% |
| `github.com/gorazana/package-skeleton/resources` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/routes` | 21 / 21 | 100.00% |
| `github.com/gorazana/package-skeleton/setup` | 21 / 31 | 67.74% |

## Functions below 80%

| Function | Location | Coverage |
| --- | --- | ---: |
| `String` | `github.com/gorazana/package-skeleton/internal/scaffold/profile.go:74` | 0.0% |
| `fail` | `github.com/gorazana/package-skeleton/setup/setup.go:76` | 0.0% |
| `install` | `github.com/gorazana/package-skeleton/setup/setup.go:62` | 25.0% |
| `main` | `github.com/gorazana/package-skeleton/setup/setup.go:19` | 50.0% |
| `main` | `github.com/gorazana/package-skeleton/cmd/configure/main.go:18` | 60.0% |
| `nilService` | `github.com/gorazana/package-skeleton/internal/container/container.go:33` | 60.0% |
| `New` | `github.com/gorazana/package-skeleton/core/services/service.go:40` | 66.7% |
| `blueprint` | `github.com/gorazana/package-skeleton/internal/scaffold/components.go:177` | 66.7% |
| `ParseComponents` | `github.com/gorazana/package-skeleton/internal/scaffold/components.go:56` | 66.7% |
| `ParseNativeContracts` | `github.com/gorazana/package-skeleton/internal/scaffold/native.go:53` | 66.7% |
| `stageInPlace` | `github.com/gorazana/package-skeleton/internal/scaffold/in_place.go:242` | 70.0% |
| `verifyStage` | `github.com/gorazana/package-skeleton/internal/installation/sync.go:207` | 74.1% |
| `choiceLabel` | `github.com/gorazana/package-skeleton/cmd/configure/experience.go:370` | 75.0% |
| `initializerKey` | `github.com/gorazana/package-skeleton/internal/installation/preservation.go:272` | 75.0% |
| `relativeHostPath` | `github.com/gorazana/package-skeleton/internal/installation/publication.go:213` | 75.0% |
| `writeStage` | `github.com/gorazana/package-skeleton/internal/installation/publication.go:220` | 75.0% |
| `saveJournal` | `github.com/gorazana/package-skeleton/internal/ownership/transaction.go:357` | 75.0% |
| `readDirectory` | `github.com/gorazana/package-skeleton/internal/scaffold/in_place.go:196` | 75.0% |
| `publishInPlace` | `github.com/gorazana/package-skeleton/internal/scaffold/in_place.go:231` | 75.0% |
| `publishWithFaults` | `github.com/gorazana/package-skeleton/internal/scaffold/scaffold.go:594` | 76.2% |
| `applyLocation` | `github.com/gorazana/package-skeleton/internal/installation/sync.go:121` | 76.7% |
| `rollback` | `github.com/gorazana/package-skeleton/internal/scaffold/in_place.go:394` | 76.7% |
| `removeEmptyDirectory` | `github.com/gorazana/package-skeleton/internal/scaffold/in_place.go:373` | 76.9% |
| `readImage` | `github.com/gorazana/package-skeleton/internal/ownership/transaction.go:84` | 77.3% |
| `writeImage` | `github.com/gorazana/package-skeleton/internal/ownership/transaction.go:364` | 77.8% |
| `openState` | `github.com/gorazana/package-skeleton/internal/ownership/transaction.go:143` | 78.1% |
| `stageWiring` | `github.com/gorazana/package-skeleton/internal/installation/publication.go:246` | 79.1% |

## Files

| Source file | Covered | Coverage |
| --- | ---: | ---: |
| `github.com/gorazana/package-skeleton/cmd/configure/dialogue.go` | 40 / 43 | 93.02% |
| `github.com/gorazana/package-skeleton/cmd/configure/experience.go` | 208 / 228 | 91.23% |
| `github.com/gorazana/package-skeleton/cmd/configure/main.go` | 147 / 149 | 98.66% |
| `github.com/gorazana/package-skeleton/cmd/configure/wizard.go` | 184 / 195 | 94.36% |
| `github.com/gorazana/package-skeleton/config/options.go` | 40 / 41 | 97.56% |
| `github.com/gorazana/package-skeleton/core/actions/create_record.go` | 10 / 10 | 100.00% |
| `github.com/gorazana/package-skeleton/core/console/commands/adopt.go` | 36 / 40 | 90.00% |
| `github.com/gorazana/package-skeleton/core/console/commands/greet.go` | 12 / 12 | 100.00% |
| `github.com/gorazana/package-skeleton/core/console/commands/publish.go` | 105 / 110 | 95.45% |
| `github.com/gorazana/package-skeleton/core/http/controllers/greeting_controller.go` | 14 / 14 | 100.00% |
| `github.com/gorazana/package-skeleton/core/http/middleware/ensure_enabled.go` | 6 / 6 | 100.00% |
| `github.com/gorazana/package-skeleton/core/http/requests/greet_request.go` | 9 / 9 | 100.00% |
| `github.com/gorazana/package-skeleton/core/models/skeleton_record.go` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/core/providers/service_provider.go` | 24 / 26 | 92.31% |
| `github.com/gorazana/package-skeleton/core/queries/find_record.go` | 7 / 7 | 100.00% |
| `github.com/gorazana/package-skeleton/core/services/service.go` | 17 / 20 | 85.00% |
| `github.com/gorazana/package-skeleton/database/migrations/create_skeleton_records.go` | 6 / 6 | 100.00% |
| `github.com/gorazana/package-skeleton/facades/skeleton.go` | 4 / 4 | 100.00% |
| `github.com/gorazana/package-skeleton/internal/container/container.go` | 11 / 14 | 78.57% |
| `github.com/gorazana/package-skeleton/internal/installation/adoption.go` | 188 / 206 | 91.26% |
| `github.com/gorazana/package-skeleton/internal/installation/inspect.go` | 235 / 250 | 94.00% |
| `github.com/gorazana/package-skeleton/internal/installation/installation.go` | 14 / 14 | 100.00% |
| `github.com/gorazana/package-skeleton/internal/installation/preservation.go` | 143 / 158 | 90.51% |
| `github.com/gorazana/package-skeleton/internal/installation/publication.go` | 158 / 179 | 88.27% |
| `github.com/gorazana/package-skeleton/internal/installation/sync.go` | 137 / 164 | 83.54% |
| `github.com/gorazana/package-skeleton/internal/metadata/metadata.go` | 6 / 6 | 100.00% |
| `github.com/gorazana/package-skeleton/internal/ownership/ledger.go` | 118 / 122 | 96.72% |
| `github.com/gorazana/package-skeleton/internal/ownership/transaction.go` | 267 / 298 | 89.60% |
| `github.com/gorazana/package-skeleton/internal/resources/resources.go` | 16 / 16 | 100.00% |
| `github.com/gorazana/package-skeleton/internal/scaffold/components.go` | 165 / 177 | 93.22% |
| `github.com/gorazana/package-skeleton/internal/scaffold/defaults.go` | 15 / 17 | 88.24% |
| `github.com/gorazana/package-skeleton/internal/scaffold/in_place.go` | 226 / 262 | 86.26% |
| `github.com/gorazana/package-skeleton/internal/scaffold/library.go` | 18 / 21 | 85.71% |
| `github.com/gorazana/package-skeleton/internal/scaffold/native.go` | 24 / 26 | 92.31% |
| `github.com/gorazana/package-skeleton/internal/scaffold/profile.go` | 16 / 17 | 94.12% |
| `github.com/gorazana/package-skeleton/internal/scaffold/publication.go` | 60 / 64 | 93.75% |
| `github.com/gorazana/package-skeleton/internal/scaffold/scaffold.go` | 476 / 514 | 92.61% |
| `github.com/gorazana/package-skeleton/internal/terminal/policy.go` | 10 / 10 | 100.00% |
| `github.com/gorazana/package-skeleton/internal/terminal/prompts.go` | 264 / 267 | 98.88% |
| `github.com/gorazana/package-skeleton/internal/terminal/theme.go` | 29 / 29 | 100.00% |
| `github.com/gorazana/package-skeleton/package.go` | 4 / 4 | 100.00% |
| `github.com/gorazana/package-skeleton/resources/embed.go` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/routes/web.go` | 21 / 21 | 100.00% |
| `github.com/gorazana/package-skeleton/service_provider.go` | 3 / 3 | 100.00% |
| `github.com/gorazana/package-skeleton/setup/setup.go` | 21 / 31 | 67.74% |

**Files with zero coverage:** 0.

## Limitations

- Nested Go modules (for example workbench/ and workbench/tools/) are separate scopes and are never added to this percentage.
- Race detection runs in make test and make verify, not in this coverage run.
- tests/generation compiles and tests generated packages in subprocesses; only the generator's in-process statements count here.

Coverage shows which statements ran, not that their behaviour is correct. Prioritise missing behaviours and failure paths rather than raising the number artificially.
