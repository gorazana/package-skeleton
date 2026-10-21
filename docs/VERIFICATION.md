# Verification evidence

Date: 21 October 2026. Framework baseline: Goravel v1.18.0.

This record covers the package architecture and authoring experience revision. The GitHub Actions run for a particular commit is the authority for that commit's CI result. Current commands and test boundaries are documented in [Testing](TESTING.md).

## Local verification

On Linux with Go **1.26.10**, these commands completed with exit status 0:

```sh
make verify
go mod tidy -diff
bash workbench/ci/verify.sh
```

The workbench script was also invoked from inside `workbench/` as `bash ci/verify.sh`; it discovers its own application directory.

| Check | Observed result |
| --- | --- |
| Package formatting and vet | Passed |
| Unit, native feature, command, resource, installer, and initializer tests | Passed with race detection |
| Complete generated-package acceptance | Passed; 231.636 seconds in this run |
| Native host installation, publication, overrides, and uninstall | Passed; 19.699 seconds |
| Workbench formatting, vet, native application, SQLite, and published migration tests | Passed with race detection; 203.535 seconds for the application suite |
| Workbench setup, environment, process, and cancellation tests | Passed with race detection |
| Root dependency files | `go mod tidy -diff` reported no changes |
| Workbench dependency files | Unchanged after the verification script's tidy check |

Generated acceptance includes in-place initialization and a separate `/v2` package with migrations enabled. Each generated package runs its own tests, vet, native installation/publishing acceptance, and workbench checks. A separate compile matrix covers nine identifiers that could conflict with import aliases.

The provider composition regression generates `parcel`, `parcel_`, and `app_`. All three root providers coexist with a host `AppServiceProvider` in Goravel's native provider repository. Their actual published provider sources also compile together and remain distinct in the host's shared providers namespace. The generated `app_` workbench successfully boots and resolves its application service.

## Fresh interactive application check

A clean disposable copy was tested with the declared minimum **Go 1.25.0**:

1. `go run ./cmd/configure` asked for the GitHub owner separately and derived the module, Go identifier, provider, and facade.
2. Accepting the suggested metadata and choosing `y` rewrote the current directory in place, replaced the README, and removed the initializer and manifest.
3. `go run -C workbench ./cmd/workbench serve` prepared both modules, created the environment, generated a nonempty native application key, built the app, and started its HTTP listener.
4. Live requests to `/`, `/example?name=Ada`, and `/example/greet?name=Ada` returned HTTP 200 and the expected greeting JSON.
5. Ctrl-C stopped the application. Repeating setup retained the complete environment file byte for byte, including the generated key and an edited configuration value.

This minimum-toolchain check proves the documented initialization and running application flow; the full cross-platform matrix is checked separately in GitHub Actions.

## Native behavior covered

- Current-container facade resolution, host replacements, provider factories, and `Fresh` behavior through application services, HTTP, and Artisan.
- Optional package route registration, defaults, custom prefix, scoped host middleware, request validation, and disabled-service responses.
- Package action/query/model persistence through SQLite, native IDs and timestamps, missing records, invalid writes, migrations, and rollback.
- Modified published migrations selected exactly once instead of bundled defaults.
- Per-key configuration defaults, application stub precedence, embedded fallback, preservation of edited resources, and source-independent compiled application startup.
- Safe in-place generation, identity rewriting, cancellation, rollback, custom module hosts, version suffixes, and optional automation.

## Review findings closed

Independent review verified the package layout, workbench isolation, public documentation, native container and HTTP integration, resource selection, and generated import aliases. Focused regressions closed provider identity collisions, legacy constructor options rejected by new optional route settings, and nil or typed-nil middleware accepted until request time. A final focused rereview found no remaining issues in those fixes.

## Boundaries

Local evidence is Linux evidence. CI defines Linux Go 1.25, 1.26, and stable lanes plus Windows and macOS stable lanes; inspect their completed run before making compatibility claims. SQLite coverage does not establish other database drivers' behavior. Native view, templ, Inertia, frontend-build, and browser/SSR guides are extension recipes; those optional profiles are not implemented or browser-tested by this base template. No release tag is implied by these checks.
