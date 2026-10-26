# Coverage measurements and baselines (skeleton only)

## Latest measurement

**Recorded:** 26 October 2026, Linux amd64, Go 1.26.0, during verification of [a149d3b](https://github.com/gorazana/package-skeleton/commit/a149d3b7a49c75a1972f7c2945fd20e264e12766). Measurements use atomic Go coverprofiles with `-coverpkg=./... -count=1`. The coverprofile is authoritative; `go tool cover -func` is advisory because it can omit package-level function literals.

| Go module | Measurement | Covered / total | Coverage | Regression floor | Target |
| --- | --- | ---: | ---: | ---: | ---: |
| Root skeleton | unit + consumer integration + real PTY sessions | 3,973 / 4,308 | **92.22%** | 91.24% | 95% |
| Nested Goravel workbench | workbench tests, including re-executed scenario processes | 325 / 379 | **85.75%** | 85.02% | 95% |

**Both existing gates pass. The 95% target is not yet reached.** Root has no file with zero coverage; workbench has one.

The initial combined root command hit its 45-minute deadline in the last framework delivery cases. Its buffered output also exposed library-toolkit and database-free installer-fixture regressions, which were corrected. Both generated coverage toolkits and the unfinished framework cases passed separate reruns. Their atomic counters were merged with the initial counters, followed by successful consumer integration, real terminal sessions and the root gate. The complete workbench coverage command passed separately. This is not a claim of one passing `make coverage-all` or `make verify` invocation.

Local reports are `coverage/index.html`, `coverage/report.md` and `coverage/report.json`; the workbench equivalents are `coverage/workbench.html`, `coverage/workbench.md` and `coverage/workbench.json`. They record scope, environment, suites and gates.

## By package (root module)

| Package | Covered / total | Coverage |
| --- | ---: | ---: |
| `(root)` | 7 / 7 | 100.00% |
| `cmd/configure` | 723 / 777 | 93.05% |
| `config` | 43 / 44 | 97.73% |
| `core/actions` | 10 / 10 | 100.00% |
| `core/console/commands` | 153 / 162 | 94.44% |
| `core/http/controllers` | 27 / 27 | 100.00% |
| `core/http/middleware` | 6 / 6 | 100.00% |
| `core/http/requests` | 9 / 9 | 100.00% |
| `core/models` | 1 / 1 | 100.00% |
| `core/providers` | 23 / 26 | 88.46% |
| `core/queries` | 7 / 7 | 100.00% |
| `core/services` | 17 / 20 | 85.00% |
| `database/migrations` | 17 / 17 | 100.00% |
| `facades` | 4 / 4 | 100.00% |
| `internal/container` | 14 / 14 | 100.00% |
| `internal/installation` | 952 / 1,055 | 90.24% |
| `internal/metadata` | 6 / 6 | 100.00% |
| `internal/ownership` | 385 / 420 | 91.67% |
| `internal/resources` | 16 / 16 | 100.00% |
| `internal/scaffold` | 1,152 / 1,267 | 90.92% |
| `internal/terminal` | 319 / 321 | 99.38% |
| `internal/testapp` | 33 / 37 | 89.19% |
| `internal/testsupport` | 1 / 1 | 100.00% |
| `resources` | 1 / 1 | 100.00% |
| `routes` | 22 / 22 | 100.00% |
| `setup` | 25 / 31 | 80.65% |

## Recorded regression baselines

The committed baseline files retain the 24 October measurements: root **92.24%** with a **91.24%** floor, and workbench **86.02%** with an **85.02%** floor. These baseline values and floors were not lowered to match the latest results. Historical reports remain in [`development/evidence/`](development/evidence/).

This document, the baseline files and `docs/development/` are removed from generated packages. Each package measures and records its own baseline.

## Scope and limits

The scopes are separate Go modules; workbench coverage is never added to the root percentage. These measurements do not establish Windows/macOS execution, other database drivers or a security review. See the local reports for the included suites and limitations, and the historical evidence for earlier platform/database checks.

## Reproduce

```sh
COVERAGE_TIMEOUT=90m make coverage-all  # allow time for the skeleton generator matrix
make coverage-check                   # re-check existing reports against committed floors
```
