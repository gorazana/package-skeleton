# Native package feature tests

The package's HTTP and persistence features run in the real consuming application
at `workbench/workbench_test.go`. That nested module installs the native Gin and
SQLite drivers. Every full application scenario runs in a fresh process because
Goravel 1.18 owns process-global application and driver state.

Run those feature tests from the package root:

```sh
go -C workbench test -count=1 -run '^TestWorkbench$' .
```

The package-owned route cases cover explicit enablement, default opt-out,
environment configuration, a nested prefix, host-supplied native middleware,
request validation, service disablement, and application binding replacement
after the route has been registered. The existing application route remains a
separate example of consuming the package through an application service and
facade wrapper.

The optional migration scenario creates a package model through
`core/actions/CreateRecord`, reads it through `core/queries/FindRecord`, and checks
real SQLite IDs and timestamps. It also checks invalid input and missing records.
Migration execution remains an explicit application choice.

Other test layers have different responsibilities:

- `tests/unit/` and colocated tests check configuration, service behavior,
  resource loading, route registration errors, and installation boundaries.
- `tests/feature/facade_test.go` exercises the native container and public
  substitution contract.
- `tests/e2e/` builds and runs a separate consuming module for native
  installation, publishing, application overrides, and uninstallation.
- `tests/generation/` checks the upstream template generator; generated packages
  do not retain that authoring tooling.

The root `go test ./...` command does not cross the workbench's `go.mod` boundary.
Use both `make verify` and `make -C workbench verify` before releasing a package.
