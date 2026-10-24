# Go statement coverage — workbench module

**Statement coverage:** 86.02% (320 / 372 statements)

## Scope and environment

| Item | Value |
| --- | --- |
| Module | `github.com/gorazana/package-skeleton/workbench` |
| Commit | `409759ea0123` |
| Go version | `go1.26.0` |
| Platform | `linux/amd64` |
| Mode | `atomic` |
| Command | `make coverage-workbench` |
| Generated at | `2026-10-24T23:38:11Z` |

## Test suites in this measurement

| Suite | Status |
| --- | --- |
| workbench module tests (go -C workbench test ./...) | passed; included |

## Baseline and gate

Measured baseline 75.20%; regression floor 74.20%; target —.
Gate result: **pass — coverage gate passed: 86.02% >= required 74.20% (8.98 points below the 95% target)**.
Cross-check with `go tool cover -func`: 86.0% (agrees).

## Packages

| Package | Covered | Coverage |
| --- | ---: | ---: |
| `github.com/gorazana/package-skeleton/workbench` | 0 / 2 | 0.00% |
| `github.com/gorazana/package-skeleton/workbench/app/facades` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/app/http/controllers` | 7 / 8 | 87.50% |
| `github.com/gorazana/package-skeleton/workbench/app/providers` | 3 / 3 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/app/services` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/bootstrap` | 8 / 10 | 80.00% |
| `github.com/gorazana/package-skeleton/workbench/cmd/workbench` | 282 / 327 | 86.24% |
| `github.com/gorazana/package-skeleton/workbench/config` | 13 / 14 | 92.86% |
| `github.com/gorazana/package-skeleton/workbench/routes` | 5 / 6 | 83.33% |

## Functions below 80%

| Function | Location | Coverage |
| --- | --- | ---: |
| `Boot` | `github.com/gorazana/package-skeleton/workbench/app/providers/app_service_provider.go:30` | 0.0% |
| `main` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/main.go:13` | 0.0% |
| `Boot` | `github.com/gorazana/package-skeleton/workbench/config/app.go:8` | 0.0% |
| `main` | `github.com/gorazana/package-skeleton/workbench/main.go:5` | 0.0% |
| `removeStagedEnvironment` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/environment.go:225` | 33.3% |
| `currentGoBinary` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/process.go:28` | 50.0% |
| `message` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/process.go:52` | 60.0% |
| `stageEnvironment` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/environment.go:165` | 66.7% |
| `ensureEnvironment` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/environment.go:59` | 66.7% |
| `mainExit` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/main.go:17` | 66.7% |
| `stopCommand` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/process_unix.go:10` | 66.7% |
| `registerOptionalPackageMigration` | `github.com/gorazana/package-skeleton/workbench/bootstrap/migrations.go:19` | 71.4% |
| `replaceEnvironment` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/environment.go:192` | 71.4% |
| `init` | `github.com/gorazana/package-skeleton/workbench/config/database.go:10` | 75.0% |
| `serveWatch` | `github.com/gorazana/package-skeleton/workbench/cmd/workbench/watch.go:12` | 77.8% |

## Files

| Source file | Covered | Coverage |
| --- | ---: | ---: |
| `github.com/gorazana/package-skeleton/workbench/app/facades/skeleton.go` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/app/http/controllers/skeleton_controller.go` | 7 / 8 | 87.50% |
| `github.com/gorazana/package-skeleton/workbench/app/providers/app_service_provider.go` | 3 / 3 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/app/services/greeting_service.go` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/bootstrap/app.go` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/bootstrap/migrations.go` | 6 / 8 | 75.00% |
| `github.com/gorazana/package-skeleton/workbench/bootstrap/providers.go` | 1 / 1 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/cmd/workbench/environment.go` | 123 / 143 | 86.01% |
| `github.com/gorazana/package-skeleton/workbench/cmd/workbench/main.go` | 8 / 13 | 61.54% |
| `github.com/gorazana/package-skeleton/workbench/cmd/workbench/process.go` | 21 / 28 | 75.00% |
| `github.com/gorazana/package-skeleton/workbench/cmd/workbench/process_unix.go` | 2 / 3 | 66.67% |
| `github.com/gorazana/package-skeleton/workbench/cmd/workbench/watch.go` | 25 / 29 | 86.21% |
| `github.com/gorazana/package-skeleton/workbench/cmd/workbench/workbench.go` | 103 / 111 | 92.79% |
| `github.com/gorazana/package-skeleton/workbench/config/app.go` | 3 / 3 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/config/database.go` | 3 / 4 | 75.00% |
| `github.com/gorazana/package-skeleton/workbench/config/http.go` | 3 / 3 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/config/logging.go` | 2 / 2 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/config/skeleton.go` | 2 / 2 | 100.00% |
| `github.com/gorazana/package-skeleton/workbench/main.go` | 0 / 2 | 0.00% |
| `github.com/gorazana/package-skeleton/workbench/routes/web.go` | 5 / 6 | 83.33% |

**Files with zero coverage:** 1.
- `github.com/gorazana/package-skeleton/workbench/main.go`

## Limitations

- Only the workbench module's own statements are measured; package code it calls is reported by make coverage.
- workbench/tools/ is a separate tooling module and is not measured.

Coverage shows which statements ran, not that their behaviour is correct. Prioritise missing behaviours and failure paths rather than raising the number artificially.
