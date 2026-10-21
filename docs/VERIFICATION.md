# Initial implementation verification

Date: 21 October 2026. Framework baseline: Goravel v1.18.0.
This record covers the initial source verification before delivery. The GitHub
Actions run for a particular commit is the authority for that commit's CI result.

## Complete development gate

On Linux using Go **1.26.10**, the following command completed with exit status 0:

```sh
make verify
```

It ran formatting checks, `go vet` for both modules, root race tests, native host
integration, and workbench race tests. The complete generated-package acceptance
matrix is part of the root tests and passed in the same run.

| Verification | Observed result |
| --- | --- |
| Core service/configuration/provider/command tests | Passed with race detection |
| Resource loader and source registration tests | Passed with race detection |
| Safe generator and CLI tests | Passed with race detection |
| Two complete generated-package profiles | Passed; 90.609 seconds combined in this run |
| Native host install/publish/override/uninstall acceptance | Passed; 17.197 seconds |
| Real Goravel workbench suite with race detection | Passed; 71.302 seconds |
| Root and nested `go mod tidy` | No changes to either module's files |

The generated profiles use different module/package identities, including an
output path containing spaces and a `/v2` module with migrations enabled. Each
generated package passes its root tests and vet, native host integration, and
workbench tests and vet. Generation does not recursively copy its authoring tests.

The declared minimum **Go 1.25.0** was also checked with the root short test suite.
The short flag skips the expensive complete generation matrix; it does not imply
that the nested workbench was independently tested by that particular command.

## Application behavior exercised

- Native setup installs once, remains idempotent, and uninstalls registrations.
- A compiled host boots without its source checkout or `go.mod`.
- Published config changes override defaults after rebuild; omitted keys retain defaults.
- Published stubs take precedence and remain editable without recompilation.
- Publication preserves existing files unless overwrite is explicit.
- A published provider replaces the bundled implementation after synchronization
  and rebuild; removing the override and rerunning setup selects the bundled one.
- Uninstall retains application-owned configuration and stubs.
- The actual Gin route serves the package service and validates invalid input.
- SQLite migrations are opt-in; native migrate and rollback alter the real schema.
- A copied workbench publishes a migration through native Artisan, adds a host-only
  column, and proves that the published migration is registered exactly once,
  executes, and rolls back. Publishing and booting alone do not alter the schema.

An additional live loopback HTTP run returned `{"message":"Hello, Ada!"}` from
the actual native application runner. Automated HTTP tests use the real Gin
adapter with a recorder and do not need a listening socket.

## Review findings closed

Independent read-only review found three issues, all corrected and rechecked:

1. Provider publication now honors Goravel's independently configurable Providers
   directory, including its import path and application-override selection.
2. Successful temporary test hosts canonicalize symlinked OS temp paths while
   intentional symlink tests still verify the generator/publisher restrictions.
3. Direct local setup documentation supplies the consuming module through
   `--main-path`; native `package:install` already supplies it.

The reviewer independently passed the provider-path regression and the previously
failing successful-generator cases with a symlinked `TMPDIR`. The workbench's
published-migration acceptance also passed with a symlinked `TMPDIR` after its
temporary host was canonicalized.

## Boundaries

The initial local evidence is Linux evidence. The workflow defines Linux Go 1.25,
1.26 and stable lanes, plus Windows and macOS stable lanes; their results must be
read from actual completed runs. SQLite coverage does not establish other database
drivers' behavior. Optional Inertia integration, browser behavior and SSR remain
separate from this package's default workbench. No release version is claimed.
