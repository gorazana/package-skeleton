# Contributing

Use the declared Go toolchain floor or a supported newer release. Run `make verify` for the package and `make -C workbench verify` for the consuming application. Start its server with `go run -C workbench ./cmd/workbench serve`; the helper prepares dependencies and environment automatically, then Air rebuilds package and application edits. Keep package changes in the root module and use the workbench as the consuming application.

See [Testing and coverage](docs/TESTING_AND_COVERAGE.md) for every command. Before opening a pull request, run `make verify` and `make coverage`. Paste the totals from `coverage/report.md` into the pull request, and list anything you could not run. Coverage must not fall below the committed baseline. Raise the baseline deliberately with `make coverage-baseline` when your change improves it; never lower it to make a change pass.

Changes to package behavior need observable tests. Installation or publication changes also need a real host compilation check. Generator changes must generate a different module/package name and verify that output, including its workbench. Do not treat mocked provider tests as application E2E.

Keep native Goravel integration explicit: Register binds services; Boot loads resources/commands. Use the framework's existing installer, publishing and AST APIs. Preserve user-published files by default, use named groups, and keep migrations separate from publication. Avoid hidden global application state in package services.

Run `go mod tidy` in the affected modules after dependency changes and commit their go.sum files. Development tools have a separate module at `workbench/tools`; preserve the Go version floor when updating Air. Keep code gofmt-clean and run `go vet` and race tests. Document compatibility changes and externally visible behavior in CHANGELOG.md.

Open a focused pull request explaining the problem, resulting behavior and validation. Dependency update pull requests require review; updates are not automatically merged.
