# <img src="docs/assets/package-skeleton.svg" width="56" height="56" alt="" align="absmiddle" /> Gorazana Package Skeleton

Create Goravel packages and standalone Go libraries with a guided terminal wizard.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)
[![Go: 1.25+](https://img.shields.io/badge/Go-1.25%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![Goravel: 1.18](https://img.shields.io/badge/Goravel-1.18-6366F1?style=flat-square)](go.mod)
[![CI: workflows included](https://img.shields.io/badge/CI-workflows%20included-64748B?style=flat-square)](.github/workflows/ci.yml)

[![Package coverage: 92.22%](https://img.shields.io/badge/Package%20coverage-92.22%25-2EA44F?style=flat-square)](docs/COVERAGE_BASELINE.md#latest-measurement)
[![Workbench coverage: 85.75%](https://img.shields.io/badge/Workbench%20coverage-85.75%25-97CA00?style=flat-square)](docs/COVERAGE_BASELINE.md#latest-measurement)

Coverage badges show the measurements recorded on 26 October 2026. The linked report documents the test runs and unchanged regression floors.

Choose your starting code, then develop with tests, coverage tooling and GitHub workflows. Goravel packages also include a development workbench.

[Get started](#1-create-your-package) · [Run tests](#2-check-that-everything-works) · [Measure coverage](#3-check-test-coverage) · [Package types](#choosing-a-package-type) · [More detail](#more-detail)

## What you need

- **Go 1.25 or newer.** Framework packages target **Goravel 1.18**.
- **Git**, **Make**, **Bash** and **Python 3** for the check and coverage commands. On Windows, use Git Bash.
- A **C compiler** for the race detector and SQLite (`gcc` or `clang`; on macOS, `xcode-select --install`).

Plain Go libraries do not depend on Goravel at all.

## 1. Create your package

```sh
git clone https://github.com/gorazana/package-skeleton.git my-package
cd my-package
go run ./cmd/configure
```

The **package studio** opens and walks you through four short steps:

1. **Name your package**: your GitHub account and a package name. Together they form the import path, for example `github.com/you/my-package`. Nothing is created on GitHub.
2. **Describe it**: the Go package name, a one-line description and the author.
3. **Choose what you are building**: the [package type](#choosing-a-package-type), how apps install it, and which example code to include.
4. **Choose a destination**: use this folder, or enter a new path such as `../billing`. Setup creates the new folder after confirmation.

Every question explains itself, and suggests a safe answer when you are unsure. Use the arrow keys or Tab to move, Space to tick a checkbox, Enter to continue, and Ctrl+C to cancel. **Nothing is written until you see the summary and choose "Create the package".** The default choice is to cancel.

Prefer typing answers line by line, or using a screen reader? Run `go run ./cmd/configure --ui=plain` (or `--accessible`). `NO_COLOR=1` turns off colour. For scripts, see [scripted creation](#scripted-creation).

> If you cloned this repository (instead of using GitHub's **Use this template** button), point `origin` at your own repository before pushing: `git remote set-url origin <your-repo-url>`. The studio never changes Git remotes.

## 2. Check that everything works

Run these from your package folder. Each one prints `ok` for every package that passed and `FAIL` for any that failed. A command that fails always exits with an error, so you cannot miss it.

| Run | What it checks | Time* |
| --- | --- | --- |
| `make test-fast` | All unit and feature tests, skipping the slow generator suites. Use it while you work. | ~15 s |
| `make test` | Every test, with Go's race detector | ~10 min |
| `make integration` | Installs the package into a real, temporary Goravel application and uses it end to end | ~15 s |
| `make -C workbench verify` | The workbench (a real Goravel app using your package): HTTP routes, database, live reload | ~3 min |
| `make verify` | **Everything CI runs**: formatting, `go vet`, all tests with the race detector, integration, workbench, terminal tests, and a check that `go.mod` is tidy. Ends with `Package verification passed.` | ~14 min |

\*Measured on a 4-core Linux machine. Generated packages are much faster, because they do not carry the generator's own test suite.

**Run a single test:**

```sh
go test -count=1 -run '^TestName$' ./path/to/package   # add -v to see each test's name and log
```

`-count=1` makes Go run the test again instead of reusing a cached result. To find test names, run `go test -list . ./path/to/package`.

> Running plain `go test ./...` on the skeleton itself? Add `-timeout=30m`: the generator suite needs longer than Go's default 10 minutes. The `make` targets already do this.

**Optional: PostgreSQL.** The workbench uses SQLite by default. To check the database code on PostgreSQL 16 as well, point the test at an empty database:

```sh
WORKBENCH_POSTGRES_HOST=127.0.0.1 WORKBENCH_POSTGRES_USER=postgres \
WORKBENCH_POSTGRES_PASSWORD=secret WORKBENCH_POSTGRES_DATABASE=workbench \
go -C workbench test -count=1 -run '^TestWorkbenchPostgreSQL$' -v .
```

Without those variables the test is skipped, and the output says PostgreSQL was **not** verified.

## 3. Check test coverage

Coverage shows which lines of your code the tests actually ran.

```sh
make coverage       # the package itself; the skeleton also tests generated packages
make coverage-all   # the package and the workbench, measured separately
```

**Latest measured coverage — 26 October 2026:**

| Scope | Covered / total statements | Coverage | Regression floor |
| --- | ---: | ---: | ---: |
| Root package | 3,973 / 4,308 | **92.22%** | 91.24% |
| Workbench | 325 / 379 | **85.75%** | 85.02% |

Setup coverage is **80.65%** and container coverage is **100%**. Both module gates pass; the 95% target remains unmet. The initial combined root run reached its 45-minute limit; corrected and unfinished suites passed isolated reruns before their counters were merged with consumer integration and terminal coverage. This was not one passing `make coverage-all` invocation. See the [measurement details](docs/COVERAGE_BASELINE.md#latest-measurement).

For a slow skeleton checkout, allow more time with `COVERAGE_TIMEOUT=90m make coverage-all`.

**Read the result in your terminal.** The last lines look like this:

```text
Root-module coverage: 92.22% (3973/4308 statements, 53 files, 0 with zero coverage)
PASS: coverage gate passed: 92.22% >= required 91.24% (2.78 points below the 95% target)
```

The gate line can say three things:

| Gate says | Meaning |
| --- | --- |
| `PASS` | Coverage is at or above your committed baseline. |
| `FAIL: coverage regression` | Coverage dropped below the baseline. The command fails, and so does CI. |
| `NOT RUN` | This package has no baseline yet, so nothing was checked. That is not a pass; see below. |

**Read the details in `coverage/`:**

| File | Open it to… |
| --- | --- |
| `coverage/index.html` | See your code line by line in a browser. **Red lines never ran**, green lines did. Start here. |
| `coverage/report.md` | Read a summary: totals, coverage per package, files with zero coverage, functions below 80%, and which test suites were included |
| `coverage/report.json` | Feed the same data to tools |
| `coverage/summary.txt` | See Go's advisory per-function list (`go tool cover -func`) |
| `coverage/workbench.html`, `workbench.md` | Check the workbench's own coverage (from `make coverage-all`) |

**Set up the regression gate** in a new package (do it once, then whenever coverage improves):

```sh
make coverage          # 1. measure
make coverage-baseline # 2. record the result in .coverage-baseline.json
git add .coverage-baseline.json && git commit -m "Record coverage baseline"   # 3. commit it after review
```

From then on, `make coverage` fails if coverage falls more than one point below that baseline. `make coverage-check` re-checks the last report without re-running the tests. Packages generated from this skeleton start with **no** baseline: each package measures and records its own.

A higher number is not the goal in itself. Write tests that check real behaviour, especially failures and edge cases; the coverage follows. The current measurement for the skeleton is in [docs/COVERAGE_BASELINE.md](docs/COVERAGE_BASELINE.md).

## 4. Develop your package

Framework packages come with a **workbench**: an ordinary Goravel application in `workbench/` that already uses your package.

```sh
go run -C workbench ./cmd/workbench serve
```

This prepares the environment (including the application key) and starts the app with live reload. Open `http://127.0.0.1:3000/<package>?name=Ada`. Save a file in the package or the workbench, and the app rebuilds itself. Use `serve --no-watch` to run once, or `setup` to only prepare it.

Your package code lives in familiar folders: `core/services`, `core/actions`, `core/queries`, `core/models`, `core/http`, `core/providers` and `core/console`. Only the folders your choices need are generated. The workbench is not shipped to people who install your package.

## 5. Install it in a Goravel app

In a Goravel application:

```sh
go run . artisan package:install github.com/you/my-package@v0.1.0
go run . artisan my_package:publish --interactive   # choose files to copy into the app and customise
go run . artisan my_package:adopt --dry-run --json  # preview taking over the full source (if allowed)
```

Publishing shows exactly what will change before it writes anything. It never overwrites files the app has edited, unless you pass `--force`. No command ever runs database migrations by itself. See [publishing and ownership](docs/PUBLISHING.md).

## Choosing a package type

| Package type (`--family`) | Choose it when you are building… | Example code included |
| --- | --- | --- |
| Goravel package (`framework`), **recommended** | a feature for Goravel apps: settings, routes, tables and commands, with a test app | Web route, database, console command |
| Plain Go library (`library`) | reusable Go code for any project, without Goravel | None |
| Web API (`api`) | HTTP endpoints with controllers and input validation | Web route, console command |
| Business module (`domain`) | a complete feature such as billing or inventory | Web route, database, console command |
| Admin panel backend (`admin`) | a business module with room for admin screens later | Web route, database, console command |
| Service connector (`adapter`) | a bridge to an outside service (payments, email, storage) | None |
| Developer tool (`tool`) | Artisan commands for developers | Console command |

You can change the example code with `--components` (any of `http`, `database` and `commands`, or `none`). The admin type does **not** include a finished admin UI: `resources/frontend` is a place to add one.

**How apps install it (`--delivery`):**

| Style | Meaning |
| --- | --- |
| `hybrid` (recommended) | A normal Go dependency, updated with `go get`. Apps may also copy chosen files, such as settings, to customise them. |
| `embedded` | A normal Go dependency only; nothing is copied into the app. |
| `application-owned` | Installing copies all of the package's code into the app (`modules/<package>`), so the app can edit it freely. Updates are then up to the app. |

Plain libraries always use `embedded`.

## More detail

### Scripted creation

Every studio answer has a flag. `--yes` skips the questions and prints the result as JSON; `--dry-run` validates without writing anything.

```sh
# Preview a database-free API package, then remove --dry-run to create it.
go run ./cmd/configure --yes --owner you --name webhooks \
  --family api --delivery hybrid --components http,commands \
  --native config,log,cache --publish config,stubs \
  --allow-source-ownership --output ../webhooks --dry-run

# A standalone Go library in a new folder.
go run ./cmd/configure --yes --owner you --name collections --family library --output ../collections
```

- `--with-migrations` switches on the example migration by default. It never runs the migration.
- `--native` lists the Goravel services your package uses (cache, log, and so on). The app provides them; the package never creates its own.
- The generated `package.gorazana.json` records every choice.

### Goravel native first

Packages use the host app's own configuration, logging, cache, auth, ORM, storage, queues, mail, validation, routing and scheduler. Apps can replace the package's service through `ServiceProvider.Factory`, which is also how tests substitute doubles.

### CI and releases

Each generated package includes GitHub CI and a release workflow, plus issue and PR templates and contributor, security and support guides.

- **CI** runs `make verify` on Linux, macOS and Windows. It also runs coverage with the summary in the job page and the full reports attached, and a PostgreSQL 16 check.
- **Private repositories:** hosted CI runs only after you set the repository variable `ENABLE_HOSTED_CI=true`. A **skipped** job is not a passing job.
- **Releases** are confirmed manually, verify the exact source first, and never overwrite an existing tag.

See [CI and releases](docs/CI_RELEASE_RUNBOOK.md) and [release conventions](docs/RELEASING.md). Before a release, run `make coverage-release`: it fails unless every coverage scope has a committed baseline and meets it.

### Guides

- [Testing and coverage](docs/TESTING_AND_COVERAGE.md): every test layer, how to read reports, baselines, pull requests and CI
- [Terminal experience](docs/TERMINAL.md): every studio question
- [Architecture](docs/ARCHITECTURE.md) · [Configuration](docs/CONFIGURATION.md) · [Native contracts](docs/NATIVE_GORAVEL_CAPABILITIES.md)
- [Publishing and ownership](docs/PUBLISHING.md) · [Workbench](workbench/README.md) · [Frontend extension points](docs/FRONTEND.md)
- [Testing layers](docs/TESTING.md) · [Release evidence](docs/VERIFICATION.md) · [Coverage baseline](docs/COVERAGE_BASELINE.md)

Gorazana is independent of the Goravel maintainers. [MIT licence](LICENSE).

## Package-specific files and extension points

Configuring a `settings` Go package creates `settings_service.go`, `settings_service_provider.go`, `settings_controller.go`, `settings_request.go`, and `settings_record.go` in their corresponding directories when those components are selected. Contracts, example commands, stubs, migrations, and workbench services follow the same identity. Shared files such as `package.go` and `config/options.go` retain their role names. The greeting operation remains runnable sample behavior to replace with your domain logic.

Generated READMEs link directly to [the first-feature guide](docs/EXTENDING.md), which covers the existing contracts, configuration/defaults/validation, provider hooks, selected components, consumer installation, and verification.
