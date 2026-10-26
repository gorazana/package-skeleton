# Reviewed dependency projection

Generation is offline and never invokes the Go command. `no_database.json` records requirements and checksum entries that `go mod tidy` removes when the SQLite-only test application is omitted. The source `go.mod` continues to own versions and the source `go.sum` owns hashes; this projection contains neither replacement versions nor checksum values.

When changing dependencies, generate temporary full, API, adapter, tool and `--no-example` packages, run `go mod tidy` in each, and review the resulting dependency boundaries. Refresh the omitted requirement paths and exact `module version` checksum keys if necessary. `TestGeneratedProfileDependenciesStayTidy` verifies every projection against Go's actual tidy output; do not suppress a mismatch. Workbench module requirements are independent and retain their native development drivers.

Generator-only `termenv` usage becomes indirect in every generated package. `urfave/cli/v3` also becomes indirect when the clean foundation omits example command tests. The plain-library path has its own minimal module.
