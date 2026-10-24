# Coverage implementation ledger

Skeleton-only maintenance record (removed from generated packages by the manifest cleanup). It records what was done, what was decided, the evidence, and what remains.

Branch: `claude/inspiring-goodall-p5wo49`, started from `feat/coverage-quality-gates` (`390db7b`), which already contained all of `feat/coverage-reporting`. Main and the `v0.3.0` tag (`2548482`) were not modified.

## Starting point (measured, Go 1.26.0, linux/amd64)

| Scope | Covered / total | Coverage | Notes |
| --- | ---: | ---: | --- |
| Root module | 2,585 / 3,685 | 70.15% | 10 files with zero coverage |
| Workbench module | 279 / 372 | 75.00% | 10 files with zero coverage |

`go test ./...` without `-timeout` exceeded Go's 10-minute default in `tests/generation`. The make targets pass 30–45 minutes; the README now says so.

## Final measurement (commit `409759e`)

| Scope | Covered / total | Coverage | Zero-coverage files | Go cross-check |
| --- | ---: | ---: | ---: | --- |
| Root module (unit + consumer integration + PTY) | 3,516 / 3,812 | 92.24% | 0 | 92.2% (agrees) |
| Workbench module | 320 / 372 | 86.02% | 1 (`workbench/main.go`) | 86.0% (agrees) |

Per-package detail: [the coverage baseline](../COVERAGE_BASELINE.md) and [evidence/](evidence/). New baselines: root floor 91.24%, workbench floor 85.02%, target 95% for both.

## Verification evidence (frozen worktree at `409759e`, Go 1.26.0, linux/amd64, 4 CPUs)

| Command | Result |
| --- | --- |
| `gofmt -l .` | no output |
| `go vet ./...` (also with `GOOS=windows` and `GOOS=darwin`) | pass |
| `make verify` (= `scripts/ci/verify.sh`: release guards, Python tests, format, vet, `go test -race -parallel=2 -timeout=30m -count=1 ./...` including the generator matrix, e2e, workbench verify, two real-PTY smoke sessions, `go mod tidy` check) | **pass**, 831 s |
| `make coverage-all` | **pass**; both gates pass; 735 s |
| `make -C workbench verify` | **pass**, 191 s |
| `go -C workbench test -count=1 -run '^TestWorkbenchPostgreSQL$' -v .` against PostgreSQL 16.15 | **pass** (and fails, as it should, against an unreachable server) |
| `go test -tags=integration -count=1 ./tests/e2e` | **pass**, 12 s |
| One-off: generate all 19 family/delivery profiles and 7 component combinations, then `go test ./...` in each (combinations also run the workbench) | **all pass** |
| `go test -run '^$' -fuzz=FuzzModuleAndPackageValidation -fuzztime=45s ./internal/scaffold` | 665,648 executions, no failure |

Incident: the first attempt at the last four steps failed with "no space left on device", because the Go build cache had grown to 29 GB over many runs. After `go clean -cache` all four passed. A single complete run uses about 5 GB of build cache, within a hosted runner's free space.

Not run here: the hosted Windows/macOS matrix and the hosted PostgreSQL job. They run in GitHub Actions; see the pull request.

## Work completed

### Reconciliation
- `feat/coverage-quality-gates` was a strict superset of `feat/coverage-reporting`; it was fast-forwarded and continued. No work was lost.

### Coverage toolkit
- `report.py`: per-package totals, zero-coverage files, functions below 80% (from `go tool cover -func`), scope/environment/suite status, baseline and target, limitations. It fails when its total disagrees with Go's own total. Repeated blocks (from `-coverpkg` or merged profiles) are counted once; mixed modes are refused; no statements is N/A.
- `gate.py`: baselines record measurement (`unit` / `unit+integration`), mode, scope, target (95%) and Go version. Incompatible measurements are refused rather than compared. NOT RUN is explicit; `--require` for release evidence; outcomes are written into the reports.
- `run.sh`: unit/feature coverage, plus consumer integration (`tests/e2e` builds the real `setup` binary and a Goravel host with `-cover`), plus real PTY sessions of the `configure` binary. All are merged with only this module's statements kept.
- `workbench.sh`: separate scope; "not applicable" without a workbench. Re-executed scenario processes now forward `-test.gocoverdir`, so their real application runs count.
- `summary.sh`: CI job summaries always say PASSED / FAILED / CANCELLED / SKIPPED, and "NOT PRODUCED" when a report is missing.
- Makefile: `coverage-release`; `make verify` now runs the complete CI script. Generated libraries get matching targets that say "not applicable" where a scope does not exist.

### Generated packages
- The toolkit is verified by *running* it inside freshly generated library and framework packages. Each establishes its own baseline and reports NOT RUN until it does.
- **Defect fixed:** in-place configuration kept the skeleton's `.coverage-baseline.json`, `.coverage-workbench-baseline.json` and `docs/COVERAGE_BASELINE.md`, so a cloned-and-configured package inherited the skeleton's floor. They are now in the manifest cleanup, and a regression test configures a real exported template in place.
- One-off sweep: all 19 family/delivery profiles and 7 component combinations pass `go test ./...` (and the workbench suite for combinations) when generated.

### Tests added (by area)
- Terminal: rich `huh` forms on injected keystrokes; real Linux pseudo-terminals for detection, sizing and resize; plain-mode retries, hints, banner and output failures.
- Configure studio: plain transcripts for every family branch, edit/invalid/cancel loops, a real library copy, flag validation, output failures at every message, an output-synchronised PTY run of the full rich flow, and folder-derived name suggestions.
- Core: HTTP controller/middleware/request, actions, queries, model, migration, provider boot/register, root provider forwarding, commands (`publish`/`adopt`, including PTY consent).
- Ownership: ledger validation, path inspection, size limits, locks, journals, recovery, and a crash-consistency matrix (every pre-commit step rolls back; committed-journal cleanup failure is recoverable; interrupted rollback is recoverable).
- Installation: adoption/publication refusals (corrupt records, identity changes, oversized/non-regular sources, application-owned reclaim), unsupported host shapes refused with no mutation, real bootstrap variants, published-provider embeddings.
- Scaffold: every incompatible profile and manifest rule, coverage-evidence exclusion, fuzzing of module/package/path validators, in-place and new-folder crash matrices, nested-repository/FIFO cleanup refusals.
- Setup: argument policy and in-process install/uninstall.
- Workbench: PostgreSQL 16 scenario (opt-in locally, required in CI), `APP_KEY` normalisation table, symlinked-workbench refusal.

### User-reported terminal experience (fixed during this work)
- The studio now opens with a separated banner, so it does not run on from `git clone` output.
- Package types and installation styles are named and explained by what they are for.
- Every question is in plain language with an explanation and an "if unsure" default. The same applies to `<package>:publish` and `<package>:adopt`.

## Decisions
- **Fault injection.** Transactional code gained nil-by-default step hooks, following the existing `applyWithHook` pattern. They prove crash consistency at each step; they never run in production.
- **Rich-select explanations are shown inline.** A cursor-following `huh` `DescriptionFunc` was rejected because the race detector showed it reads the bound value from a background goroutine.
- **Consumer evidence is merged, not added.** Integration and PTY profiles are merged by block identity and filtered to this module, never summed as separate percentages.
- **PostgreSQL is opt-in locally.** Without a server the test skips and says PostgreSQL is not verified. CI fails if it skipped instead of passing.

## Remaining gaps (why, and what would close them)

| Area | Uncovered code | Why | What would close it |
| --- | --- | --- | --- |
| `internal/scaffold`, `internal/ownership`, `internal/installation` | Error checks immediately after real `Rename`/`Mkdir`/`Write`/`Sync`/`Remove` calls | The crash matrices fail each step *before* the system call; the post-call checks run only if the kernel itself refuses (full disk, I/O error, permissions; the CI and this container run as root) | A non-root runner with a read-only or full filesystem (for example a small tmpfs), or an OS-level fault injector |
| `setup/setup.go` | Application-owned `install` branch, `fail` | `metadata.Delivery` is a constant; the branch exists only in application-owned generated packages | Already exercised by the generated application-owned e2e profiles in `tests/generation`, but those run in separate modules and are not merged |
| `cmd/configure/main.go`, `workbench/main.go`, `workbench/cmd/workbench/main.go` | `os.Getwd` failure and `os.Exit` wrappers | Entry points | The PTY and e2e runs cover `main` itself; the `Getwd` failure needs a deleted working directory |
| `cmd/configure` rich validators | Typing an invalid owner/name in the rich form | The PTY test drives the happy path and Ctrl+C | More PTY steps typing invalid text, then correcting it |
| Workbench | `.env` creation races and I/O failures, coloured output on a character device | Concurrency and device-dependent | A PTY-attached workbench test and a racing writer |

Not verified here: Windows and macOS execution (they cross-compile, and the CI matrix runs them); MySQL and SQL Server; frontend (there is no frontend code). Permission-denied behaviour is not verifiable as root.
