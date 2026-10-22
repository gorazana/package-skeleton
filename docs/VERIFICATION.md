# Verification evidence

Updated: 22 October 2026. Framework baseline: Goravel v1.18.0.

This record covers the package architecture, authoring experience, and live-reload revision. The GitHub Actions run for a particular commit is the authority for that commit's CI result. Current commands and test boundaries are documented in [Testing](TESTING.md).

## Live-reload verification

The default `serve` command now runs pinned Air tooling. The helper's regression test starts a real HTTP application that imports its parent package. It also creates an explicit Go workspace containing the package and workbench, while keeping the separate tools module outside that workspace.

The regression verifies that:

- An atomic save to parent-package Go code changes the HTTP response.
- Workbench Go code, `.env`, and a template change become visible after a rebuild.
- A compilation error stops the old listener; a subsequent valid save recovers it.
- An edit inside the excluded runtime storage directory does not restart the process.
- Cancellation stops the application listener, and existing environment settings and the application key remain intact.

The full helper race suite passed with **Go 1.25.0**. The workbench verification script also passed with **Go 1.26.10**, including its native application suite, formatting, vet, race checks, and unchanged application/tool dependency files.

Package vet and the unit, feature, command, resource, installer, and initializer race suites passed. After correcting the template's changelog ownership declaration, the complete two-profile generated-package acceptance test passed with Go 1.26.10 (105.763 seconds), including both generated workbenches and their real Air regressions. The focused in-place safety suite passed with Go 1.25.0, and the root native installation/publication acceptance passed with Go 1.26.10 (15.414 seconds). Generated packages receive a fresh Unreleased changelog without the skeleton's release history or initializer-only changelog template.

A separate fresh generated package was run with **Go 1.25.0**, using only the documented `serve` command. Live HTTP checks confirmed successive changes to the parent package service, workbench service, `.env`, and embedded package stub. Both the workbench route and package-owned route returned the updated responses. The native application key remained unchanged and Ctrl-C closed the listener.

Independent source review corrected Air's nested directory exclusions for Windows path separators and isolated the tool build from an application's `go.work`. The regression includes both conditions. Cross-platform execution results belong to the completed GitHub Actions run for the release commit.

The HTTP fixture also resolves temporary-directory symlinks before declaring its Go workspace. macOS can otherwise expose one checkout through both `/var` and `/private/var`, causing Go to reject the application as outside its workspace when the shell uses the physical path. A direct Go build reproduced this path mismatch without Air; using a canonical fixture path corrected it.

Air reloads the server; the browser still needs a refresh. Frontend HMR and automatic browser refresh are separate optional integrations. One bounded upstream behavior remains: cancelling Air during an active build can leave that build command running until it finishes, and a rapid-startup cancellation can expose an Air watcher cleanup panic. Normal running-application shutdown is covered above; this record does not claim that every compiler subprocess is immediately cancelled on Unix.

## Architecture baseline verification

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
