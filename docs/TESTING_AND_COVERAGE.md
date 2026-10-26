# Testing and coverage

This guide is shipped with every package generated from the Gorazana skeleton and with the skeleton itself. Commands run from the package root unless stated otherwise.

## Quick start

| I want to… | Run |
| --- | --- |
| Install dependencies | `go mod download` (and `go -C workbench mod download` if the package has a `workbench/`) |
| Run one test | `go test -count=1 -run '^TestName$' ./path/to/package` |
| Run a quick check while you work (skips slow suites) | `make test-fast` |
| Run all package tests (with the race detector) | `make test` |
| Run the consumer integration tests | `make integration` (framework packages; plain libraries print "not applicable") |
| Run everything CI runs | `make verify` |
| Produce an HTML coverage report | `make coverage`, then open `coverage/index.html` |
| Measure the workbench separately | `make coverage-workbench` |
| Measure every scope | `make coverage-all` |
| Re-check reports against baselines | `make coverage-check` |
| Record this package's own baseline | `make coverage-baseline` (and `make coverage-workbench-baseline`), then review and commit |
| Produce release evidence | `make coverage-release` (fails unless every scope has a committed, passing baseline) |

Requirements: Go (the version in `go.mod` or newer), Bash, Make, Python 3 and a C compiler for race tests. Run the commands with `GOWORK=off` if you use a Go workspace; the scripts set it themselves.

Coverage scripts preserve `GOTOOLCHAIN` when you set it. When unset, Go uses its configured default toolchain policy, including automatic version switching; set `GOTOOLCHAIN=local` explicitly to require your installed version.

## Test layers

| Layer | Where | What it proves |
| --- | --- | --- |
| Unit | colocated `*_test.go`, `tests/unit` | Pure decisions, validation, configuration, parsing and error paths. Hand-written doubles pin each contract. |
| Database (root) | `core/actions/store_sqlite_test.go`, `internal/testapp` | Real SQLite transactions, rollback after database faults and concurrent writers in isolated Goravel processes; included in root coverage. |
| Feature | `tests/feature` | Package components working through Goravel's real container and facades. |
| Integration (consumer) | `tests/e2e` (build tag `integration`) | A temporary consuming Goravel application installs the package with the real `setup` binary, publishes resources, overrides providers and uninstalls. |
| Workbench | `workbench/` (separate Go module) | The package inside a full Goravel application: real HTTP (Gin), SQLite migrations and rollback, published resources. PostgreSQL 16: `go -C workbench test -run '^TestWorkbenchPostgreSQL$' -v .` with `WORKBENCH_POSTGRES_*` set. |
| Terminal | `internal/terminal`, `cmd/configure`, `scripts/ci/terminal_smoke.py` | Rich keyboard forms on injected keystrokes and real pseudo-terminals; plain, accessible, `NO_COLOR`, redirected and CI behaviour. |
| Fuzz | `Fuzz*` functions | Security-sensitive parsers and validators. Run with `go test -run '^$' -fuzz=FuzzName -fuzztime=30s ./path`. |

Tests use `-count=1` for evidence so cached results are never reported as a new run. Avoid sleeps: synchronise on observable events (for example, wait for text a terminal renders).

## Coverage reports

`make coverage` writes these files to `coverage/`:

| File | Contents |
| --- | --- |
| `coverage.out` | Go coverprofile (unit + integration, merged by block) |
| `unit.out`, `integration.out` | The individual profiles that were merged |
| `index.html` | Self-contained report with statement totals, packages, filterable file navigation, Go source highlighting, baseline/gate and measurement details; red blocks never ran, green blocks executed |
| `summary.txt` | Advisory `go tool cover -func` summary: named functions and its function-based total; package-level function literals may be omitted |
| `report.md` | Readable report: totals, scope, Go version, platform, suites, baseline and gate, packages, functions below 80 %, files, zero-coverage files and limitations |
| `report.json` | The same evidence for tools and CI |

`make coverage-workbench` writes `workbench.out`, `workbench.html`, `workbench-summary.txt`, `workbench.md` and `workbench.json`.

The HTML report opens directly from disk and needs no network access. Choose a file or filter the file list to inspect its source; file links can be bookmarked. Open **Packages** for package totals and **Measurement details** for test suites, environment and limitations. Go renders the source coverage spans, and the HTML gate status is recorded alongside the JSON and Markdown results.

### How the numbers are measured

- **The Go coverprofile is the source of truth.** Statement totals and gates use its instrumented blocks. `go tool cover -func` provides an advisory function summary; it can omit package-level function literals and therefore report a different total. Reports explain this difference without changing the profile totals or failing the run. Malformed profiles and function-summary output still fail validation.
- **One module per percentage.** The root percentage covers the root Go module with `-coverpkg=./...`. `workbench/` and `workbench/tools/` are separate modules: the workbench is measured and gated on its own, and the two numbers are never added together.
- **Real consumers count, honestly.** When `tests/e2e` exists, its `setup` binary and temporary host application are built with `-cover`. The statements they execute are merged into the root profile. The host application's own code is filtered out. Set `COVERAGE_INTEGRATION=0` to skip this; the report then says **SKIPPED**.
- **Repeated blocks are counted once.** Go writes one copy of each block per test binary when `-coverpkg` is used. Merging unit and integration profiles repeats blocks too. A block counts as covered if any copy ran.
- **No statements means N/A.** A brand-new library with no code shows N/A, not 0 %. A baseline cannot be recorded until there is real code.

Coverage shows which statements ran, not that they behave correctly. A covered line without an assertion proves little; prefer tests that check outcomes and failure paths.

## README identity and badges

Use the selected repository name in the heading. Add an icon that identifies this package, sourced from the Gorazana ecosystem when available; vendor it unchanged with its source commit and SHA-256 digest. The skeleton icon identifies the scaffolding tool and is not inherited by generated packages.

Generated READMEs include badges for the license, Go version and included CI workflow. Goravel packages also show their framework version. The workflow badge means the workflow is included; it does not claim that a run passed. Private repositories require `ENABLE_HOSTED_CI=true` to opt in to hosted checks.

Add coverage badges only after measuring this package and committing its own baseline. Label recorded values **Package baseline** and **Workbench baseline**, and link them to the corresponding committed baseline or a dated evidence report. Keep the numbers in sync when recording a new baseline. Do not copy the skeleton's percentages into a generated package, or present a skipped CI job as passing.

## Baselines and the regression gate

A package never inherits another package's percentage. To set up the gate:

1. Run `make coverage` and read `coverage/report.md`.
2. Run `make coverage-baseline`. It writes `.coverage-baseline.json` with the measured percentage, a floor one point lower and the 95 % target.
3. Review the file and commit it. Do the same for the workbench with `make coverage-workbench-baseline`.

After that, `make coverage` fails if coverage drops below the floor. The gate also refuses to compare different measurements: another mode, another scope, or `unit` against `unit+integration`. Until a baseline exists, the report says **NOT RUN**. That is not a pass, and `make coverage-release` fails.

Raise a baseline by re-running `make coverage-baseline` after coverage improves, and say so in the pull request. Never lower it just to make a change pass.

## Understanding the results

1. Start with **Files with zero coverage** and **Functions below 80 %** in `report.md`.
2. Open `coverage/index.html` and read the red lines in those files.
3. Ask what behaviour is untested: a refusal, a rollback, an invalid input? Write a test that fails without the behaviour, then make it pass.
4. Some code cannot run in ordinary tests: `main()` functions, and defensive I/O error returns such as a failed `fsync`. Prefer exercising it in an integration or subprocess test. Otherwise leave it uncovered and say so in the pull request. Do not delete checks or add empty tests to raise the number.

## Pull requests and CI

Include in your pull request:

- what you changed and which tests prove it;
- the commands you ran and their results (copy the totals from `coverage/report.md`);
- anything you could not run, stated plainly.

CI (`.github/workflows/ci.yml`) runs `scripts/ci/verify.sh` on Linux, macOS and Windows. A separate coverage job runs `make coverage-all`, writes the reports to the job summary and uploads the full `coverage/` folder as an artifact. The summary states **PASSED**, **FAILED**, **CANCELLED** or **SKIPPED** explicitly. A failed test or gate fails the job even though the summary and artifact are still produced. In private repositories, hosted CI runs only when `ENABLE_HOSTED_CI=true`. A skipped job is not a passing job. Persistent self-hosted runners only run trusted pushes and manual dispatches, never pull requests from forks.

## Preparing a release

1. `make verify` (and `make -C workbench verify` where applicable).
2. `make coverage-release`: every scope must have a committed baseline and meet it.
3. Attach or link `coverage/report.md` in the release pull request.
4. Follow [RELEASING.md](RELEASING.md).

## Limitations to state honestly

- Windows and macOS run in the CI matrix; pseudo-terminal tests are Linux/POSIX only and are skipped elsewhere.
- The workbench defaults to SQLite. `TestWorkbenchPostgreSQL` runs the migration, ORM create/find and rollback scenario on a real PostgreSQL server. It needs `WORKBENCH_POSTGRES_HOST` (plus `_PORT`, `_USER`, `_PASSWORD`, `_DATABASE`) pointing at an empty UTF-8 database; without them it is **skipped and PostgreSQL is not verified**. CI runs it against a `postgres:16` service and fails if the test skipped instead of passing. Other engines (MySQL, SQL Server) are not verified.
- Optional frontend code (if you add one under `resources/frontend`) needs its own test runner, such as Vitest. Its coverage is separate from Go coverage.
- Tests that run as the root user cannot verify permission-denied behaviour; such checks are skipped or replaced by other failure modes.
