# Gorazana Package Skeleton

**A configurable package studio for native Goravel packages and independent Go libraries.**

Choose a package family, optional components, native framework contracts and source-ownership policy. Preview the result, then generate a real package with its own tests, a consuming workbench where appropriate, and GitHub verification and release workflows.

Requires **Go 1.25+**. Framework packages target **Goravel 1.18**; the workbench uses the official Gin and SQLite adapters. Verification shortcuts also require Bash, Python 3, Git and a C compiler for race/SQLite checks. Plain libraries have no Goravel runtime dependency.

## Start the package studio

```sh
git clone https://github.com/gorazana/package-skeleton.git my-package
cd my-package
go run ./cmd/configure
```

In an interactive terminal this opens the package studio: a separated banner, then four short steps (name, description, what you are building, where to create it). Every question explains itself in plain language and suggests a safe answer when you are unsure. Use the arrow keys or Tab to move, Space to tick checkboxes, Enter to continue and Ctrl-C to cancel. Nothing is written until you review the summary and choose **Create the package**; the default choice is cancel. See [the terminal guide](docs/TERMINAL.md) for every question.

`--ui=plain` provides the complete line-oriented form; `--accessible` also chooses that presenter. `NO_COLOR=1` or `--no-color` removes colour without disabling keyboard navigation. CI and redirected streams do not receive cursor animation. Existing line-oriented scripted transcripts remain compatible in automatic mode; use explicit `--yes` flags and JSON for new automation.

The wizard can configure a clone in place or create a new directory. In-place configuration keeps Git history and unrelated files, removes template-authoring tools, and leaves the directory name unchanged. A pure library is generated into a new directory to avoid destructive conversion of a framework checkout.

## Testing quick start

```sh
go mod download                       # dependencies (workbench: go -C workbench mod download)
go test -count=1 -run '^TestName$' ./internal/scaffold   # one test
make test                             # all root tests with the race detector
make integration                      # real consuming Goravel application (tests/e2e)
make verify                           # everything CI runs
make coverage                         # HTML/Markdown/JSON report in coverage/ (open coverage/index.html)
make coverage-all                     # root and workbench, measured separately
make coverage-check                   # compare the last reports with the committed baselines
```

The full root suite (including generator consumer tests) takes several minutes; `make` targets set a 30–45 minute timeout. A plain `go test ./...` hits Go's default 10-minute limit, so pass `-timeout=30m`. Coverage, baselines, CI evidence and release steps are explained in [Testing and coverage](docs/TESTING_AND_COVERAGE.md); the current measurement is in [the coverage baseline](docs/COVERAGE_BASELINE.md).

## Families are presets, not rigid templates

| Studio choice (`--family`) | Choose it when you are building… | Example code included by default |
| --- | --- | --- |
| Goravel package (`framework`, recommended) | a feature for Goravel apps: settings, routes, tables and commands, with a test app | Web route, database, console command |
| Plain Go library (`library`) | reusable Go code for any project, without Goravel | None |
| Web API (`api`) | HTTP endpoints with controllers and input validation | Web route, console command |
| Business module (`domain`) | a complete feature such as billing or inventory | Web route, database, console command |
| Admin panel backend (`admin`) | a business module with room for admin screens later | Web route, database, console command |
| Service connector (`adapter`) | a bridge to an outside service (payments, email, storage) | None |
| Developer tool (`tool`) | Artisan commands for developers | Console command |

Use `--components http,database,commands` or any subset; `--components none` omits all business examples. Lifecycle commands are separate from the optional greeting command. These presets do not implement the business functionality of Media, Billing, Defender or other future packages. The admin preset does **not** install a finished Vue/Inertia UI: `resources/frontend` and the frontend guides are extension points.

## Delivery and ownership

**Embedded:** the application consumes the Go dependency; no resources are exposed for publication. **Hybrid:** the implementation remains a dependency while selected configuration, provider, migration and stub files may be published. **Application-owned:** native installation adopts the runtime source into a new local Go module, normally `modules/<package>`, and records an explicit host `go.mod` replacement. Imports remain valid, and `go get` cannot silently overwrite that local copy.

The six framework families support all three modes. Plain Go libraries use embedded delivery. Authors may separately allow source adoption in an embedded or hybrid package with `--allow-source-ownership`; source ownership is mandatory for application-owned delivery. Copyright and licence terms remain in force; ownership here means responsibility for maintaining source.

```sh
# A database-free API package with selective publishing and native host services.
go run ./cmd/configure --yes --owner gorazana --name webhooks \
  --family api --delivery hybrid --components http,commands \
  --native config,log,cache --publish config,stubs \
  --allow-source-ownership --output ../webhooks --dry-run

# Remove --dry-run to create the reviewed package. The destination must not exist.
# A standalone library:
go run ./cmd/configure --yes --owner gorazana --name collections \
  --family library --delivery embedded --output ../collections
```

`--with-migrations` controls registration of the example migration, **not execution**. It requires the database component. `--publish migrations` is an independent decision to allow source publication. The generated `package.gorazana.json` records the resolved family, delivery, components, native contracts and ownership policy.

## Goravel native first

Use the host's existing configuration, logging, cache, auth, authorization, ORM, storage, queue, mail, validation, routing and scheduler implementations. `--native` records validated contract requirements and native provider ordering; it does not create drivers or replace the application's services. The root `ServiceProvider.Factory` receives `foundation.Application` and typed package options for custom implementations and test doubles. Optional services should be resolved lazily at the operation boundary.

Package implementation lives in familiar `core/services`, `core/actions`, `core/queries`, `core/models`, `core/http`, `core/providers` and `core/console` folders, generated only where relevant. The workbench is a separate ordinary Goravel application with its own `app/`, `bootstrap/`, `config/`, `routes/` and database. The root provider and public contracts stay small.

## Develop a framework package

```sh
go run -C workbench ./cmd/workbench serve
```

The command prepares missing environment settings and the application key, preserves existing values, and starts Air live reload. The application greeting is at `http://127.0.0.1:3000/<package>?name=Ada`. `serve --no-watch` builds and runs once. `setup` prepares without starting. Workbench/tooling modules are excluded from the consumer's Go module archive.

A consumer installs through native Goravel:

```sh
go run . artisan package:install github.com/gorazana/example@v0.1.0
# Commands below exist only when the author permits the corresponding capability.
go run . artisan example:publish --interactive
go run . artisan example:publish --tag=config --dry-run --json
go run . artisan example:adopt --dry-run --json
```

The publish wrapper adds preview, ownership hashes, conflict detection and a recoverable source transaction to Goravel's native resource paths and registration modifiers. Updates preserve user edits; `--force` is an explicit overwrite. Source adoption refuses existing unrelated destinations. Installation, publication and uninstall never execute database migrations or delete adopted source. Read [publishing and ownership](docs/PUBLISHING.md) before automating maintenance.

## Verify and release

```sh
bash scripts/ci/verify.sh       # full portable acceptance entry point
make verify                    # package formatting, vet, race and native integration
make -C workbench verify        # consuming application + real live reload
```

The skeleton's test suite generates all **19 supported family/delivery combinations**, compiles their real modules and consumers, and exercises representative installation/ownership flows. It also tests generated `/v2` imports, module ZIP distribution, overwrite protection, rollback and real-terminal interaction.

Every generated profile includes GitHub issue/PR forms, contributor/security/support guidance, Dependabot, categorized release notes, CI and a manually confirmed semantic release workflow. Public repositories can use the hosted matrix; private hosted runs require `ENABLE_HOSTED_CI=true`. Persistent self-hosted runners accept trusted push/manual events only. Configure runner labels and release readiness explicitly; generation does not administer GitHub settings or create repositories.

A release verifies the exact source before the publication job obtains write permission. Existing version tags are immutable. Go `/v2` module paths require matching major versions. See [CI and releases](docs/CI_RELEASE_RUNBOOK.md) and [release conventions](docs/RELEASING.md).

If you cloned this repository rather than using GitHub's template button, point `origin` at your own repository before pushing. The generator intentionally does not change Git remotes.

## Guides

[Architecture](docs/ARCHITECTURE.md) · [Configuration and replacement services](docs/CONFIGURATION.md) · [Native contracts](docs/NATIVE_GORAVEL_CAPABILITIES.md) · [Terminal experience](docs/TERMINAL.md) · [Publishing and ownership](docs/PUBLISHING.md) · [Workbench](workbench/README.md) · [Frontend extension points](docs/FRONTEND.md) · [Testing](docs/TESTING.md) · [Release evidence](docs/VERIFICATION.md)

Gorazana is independent of the Goravel maintainers. [MIT licence](LICENSE).
