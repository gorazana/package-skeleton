# Verification evidence and release gates

Revision: 24 October 2026. Native framework baseline: Goravel v1.18.0.

The universal-package revision supersedes the older two-profile verification
record. Historical results remain in Git history; they do not certify a new
commit. Use the completed Actions run and the evidence recorded on pull request
#5 for the exact candidate being merged. Skipped and cancelled jobs are never
counted as passing checks.

## Repeatable verification

Run `bash scripts/ci/verify.sh` from any directory. Release candidates additionally
run `bash scripts/ci/verify-release.sh`, which requires clean tracked and
untracked source. The latter should run after changes have been committed.

The pipeline checks package/Go-module identity, release guards, formatting, vet,
the complete root race suite, native installation, the consuming Goravel
workbench, real terminal keyboard interactions, and module tidiness. Tests do
not require Desktop Commander or a self-hosted machine; a suitable local or
hosted Go/C/Python environment can execute the same commands.

## What the generator matrix verifies

Six Goravel families (framework, API, domain, admin-backend, adapter and tool)
are generated in embedded, hybrid and application-owned modes. A standalone
library uses embedded mode only: **19 supported combinations** in total.
Every generated module is compiled; its unit/feature/command tests and consumer
workbench are exercised as applicable. Representative generated consumers also
exercise native installation and publishing. The all-features profiles run the
complete HTTP, SQLite, migration and live-reload workbench tests. Four additional
custom selections cover the combinations not represented by family presets,
so all eight HTTP/database/business-command on/off combinations are exercised.

The admin preset is a backend foundation with frontend extension points, not a
finished Vue/Inertia interface. PostgreSQL, provider-specific network behaviour,
and future UI browser workflows belong to the packages that actually add those
capabilities.

## Regressions included in this revision

- Publication metadata is validated structurally rather than by whitespace.
  Legacy fixtures keep their documented defaults without permitting unsupported
  publication choices.
- Generated no-HTTP consumers inspect Goravel's native route registry. An empty
  HTTP 200 from an unmatched framework fallback is not evidence that a package
  route was registered. Enabled routes must actually return the package response.
- Custom database-only consumers use the pinned Goravel migration command
  contract, without an unsupported `--force` flag; both up and down effects are
  asserted against SQLite.
- Native capabilities come from Goravel's binding registry rather than a second
  hardcoded list. Terminal search/checkbox tests select by capability name.
- Large native-service menus have a bounded scrolling viewport, keeping the
  title, focus and keyboard instructions visible. The PTY harness tests
  monochrome selection, search, cancellation, resizing and coloured interaction.
- Publication and source-adoption changes use checked snapshots, explicit locks,
  rollback/recovery journals and preserved application edits. Migrations are not
  executed by publication or adoption.
- Release publication atomically creates the exact verified tag before creating
  the GitHub Release. A pre-existing/racing tag, mismatched checkout or failed
  tag claim prevents publication. Released versions are never force-moved.

## Test resource limits

The full generator matrix runs with `-timeout=30m -parallel=2`. Its subprocesses
have explicit eight-minute limits. The dedicated shared-laptop runner limits
`GOMAXPROCS=2` and `GOFLAGS=-p=2`; this bounds compilation load rather than
removing verification. The previous ten-minute aggregate limit could stop a
correct consumer suite before the matrix completed.

## Evidence boundaries

The sandbox environment for this revision is Linux amd64 with Go 1.26.0,
CGO/race support and the pinned dependency graph. Offline dependency archives
were checksum-checked; offline Go runs used a local file proxy. This is not an
online vulnerability scan, and disabling online checksum lookups in that
isolated environment is not a recommended production configuration.

Linux evidence does not prove Windows/macOS runtime behaviour or the declared
Go 1.25 minimum. The optional hosted matrix supplies those additional lanes.
Private repositories require hosted-minute opt-in; the existing dedicated
runner can provide Linux evidence without changing billing. Package-specific
PostgreSQL, browser and external-service suites must be added when promised.

The CI workflow preserves logs and the exact source snapshot on failure as
well as success. Release verification runs with a read-only token; only the
subsequent publication job receives write permission. No source build, test,
artifact upload or prepared workflow alone implies that a release was published.
