# Releasing a generated Goravel package

1. Give the package its real module path and public API, and replace or remove example domain behavior.
2. Confirm the dependency floor and compatibility matrix against released Goravel source. Test the package and its actual workbench with `make verify` and `make -C workbench verify`.
3. Generate a fresh package from the template and verify that renamed result when changing template machinery.
4. Review installation, publishing, application override precedence, migration history and non-destructive uninstall. Record any platform/database/browser limitations.
5. Update CHANGELOG.md, commit the candidate, and record successful local verification or actual hosted CI results for that exact commit. State which toolchains and platforms actually ran.
6. Create an explicit semantic-version Git tag and release notes when the package is ready for consumers. A push or green test run does not create a release automatically.

Use Go module semantic import versioning for a future major version v2 or later. Explain migrations and API changes before consumers upgrade. Pin important dependencies, review updates and avoid committing credentials, local databases, application logs or generated binaries.

The template workflow does not automatically merge dependency pull requests, push changelog commits, or publish releases. Repository access settings and release publication are managed separately from the package's MIT license.

## Verify without hosted Actions

`make verify` and `make -C workbench verify` run the checks directly on your machine; neither needs GitHub Actions or a runner registration. For release evidence, start from a clean committed checkout, save the command output outside the repository, record `git rev-parse HEAD` and `go version`, and confirm `git status --porcelain` is still empty afterward. Record additional database, browser and platform checks required by your actual package. Linux execution does not establish native Windows/macOS results.

The hosted workflow runs automatically for public repositories. Private repositories opt in by setting the repository variable `ENABLE_HOSTED_CI` to `true`; without it, jobs skip before allocating a runner. That opt-in can consume the account's Actions allowance. A skipped or billing-blocked job is not test evidence. See [GitHub Actions billing](https://docs.github.com/en/billing/concepts/product-billing/github-actions) for current public-hosted and self-hosted options.

## What a consuming application receives

The authoring repository contains the package and a complete development
application. They have separate module boundaries:

| Module | Purpose | Included in the package's module ZIP? |
| --- | --- | --- |
| Root `go.mod` | Package API, provider, native installer, resources and tests | Yes |
| `workbench/go.mod` | Example Goravel application and its development command | No |
| `workbench/tools/go.mod` | Air and its build/watch dependencies | No |

Go creates a module ZIP for the requested module and version. It omits directories
that contain their own `go.mod`, including their contents. The entire `workbench/`
tree is therefore absent from the root package archive. This is a Go module rule;
it does not depend on `.gitignore`, a release script, or a GitHub source archive.
See the [Go module ZIP specification](https://go.dev/ref/mod#zip-files).

Initialization retains the workbench in the author's repository and removes the
one-time `cmd/configure`, `internal/scaffold`, `tests/generation`, and template
manifest. Keep development commands, application examples and their Go tool
directives under the workbench modules. Do not add a root requirement or runtime
import of either workbench module. Commit the nested `go.mod` files; removing one
changes the distribution boundary.

### Downloaded source, dependencies and the final executable

These are different surfaces:

- **Module source:** the archive includes package Go code, the native `setup/`
  command, publishable resources, tests, documentation, and repository files such
  as the Makefile and workflow definition. Go module archives are source
  distributions. Downloading these files does not run their commands or compile
  tests into the application.
- **Selected dependency graph:** Goravel 1.18's native `package:install` runs
  `go get`, `go mod download all`, the package's setup command, and `go mod tidy`.
  The download step can fetch dependencies present anywhere in the selected
  graph, including tools or test libraries required by the framework itself.
  For example, Goravel 1.18 declares Mockery in its own module. The package does
  not add the workbench's Air, Hugo, Sass tools or Gin adapter. The root
  SQLite requirement supports isolated package tests; the adapter and its engine
  must stay outside package/setup runtime import closures and the linked application.
- **Compiled application:** Go compiles the imported packages and their
  dependencies. Workbench commands, Air, generator code, and package tests are
  outside that import closure. Bundled runtime resources selected by `go:embed`
  remain available in the executable; published application files remain the
  application's responsibility.

The package's source-rewriting dependencies are intentional. `github.com/dave/dst`
and `golang.org/x/mod` support native installation and provider/migration
publication; `golang.org/x/tools` also appears through that functionality. Their
names do not make them workbench-only dependencies. The retained publication
commands require this code in a consuming application.

The installer uses Go's module cache and registers the package's provider in the
application. It does not copy the workbench into the application or prepare Air.
Cloning the repository, downloading a GitHub repository archive, or using a local
`replace` can expose the full authoring tree. Go may also fetch a repository into
its VCS cache when using direct source-control downloads. Those are distinct from
the root module ZIP and the linked application.

The upstream command sequence and dependency declarations can be inspected in
[Goravel 1.18's installer](https://github.com/goravel/framework/blob/v1.18.0/foundation/console/package_install_command.go)
and [module manifest](https://github.com/goravel/framework/blob/v1.18.0/go.mod).

### Verify the boundary before releasing

`TestDistributionExcludesDevelopmentModules` stays in every generated package.
It rejects root Go tool directives and checks the root requirements, selected
module graph, and package/setup import closures for workbench dependencies and
its development tools. Run it directly with:

```sh
go test -count=1 -run '^TestDistributionExcludesDevelopmentModules$' ./tests/unit
```

The skeleton's generator acceptance additionally creates a real module ZIP,
installs it through native `package:install` using a temporary module proxy and
fresh module cache, inspects the downloaded archive and compiled application, and
runs the package command outside the source tree. This proves the current
generator's distribution behavior without a local replacement. The generator
test is removed during initialization; the retained dependency guard and native
installation/publishing tests remain available to package authors. See
[testing](TESTING.md) for the complete verification commands.
