# Goravel Package Skeleton

Build native Goravel packages with a service provider, container binding, facade, configurable defaults, Artisan commands, and publishable resources. An included Goravel application lets you develop and test the package before releasing it.

**Requirements:** Go 1.25+ and Git. The framework baseline is Goravel 1.18, with the official Gin and SQLite adapters in the workbench.

## Create a package

### 1. Get the template

Clone it into the directory you want to use for your package:

```sh
git clone https://github.com/gorazana/package-skeleton.git example
cd goravel-example
```

Change the final `goravel-example` to your preferred directory name. You can also choose [Use this template](https://github.com/gorazana/package-skeleton/generate) on GitHub, create your own repository, and clone that repository instead.

### 2. Run the initializer

```sh
go run ./cmd/configure
```

**No flags are required.** The initializer asks one question at a time:

```text
GitHub username or organization: acme
Repository name [goravel-example]:
Go package identifier [example]:
Description [A configurable native Goravel package.]:
Author [Package contributors]:
Enable example migrations by default? [y/N]:
```

Enter your own GitHub owner. The module path is built from your answers: `github.com/acme/goravel-example`. Press Enter to accept any suggested value. Changing the repository name updates the suggested Go identifier; you can also choose that identifier yourself.

After showing a short summary, the initializer asks:

```text
y configure / n cancel / e edit
Apply changes? [y/N/e]:
```

Type **y** to apply, **e** to revise your answers, or **n** to cancel. Enter cancels. Nothing is written before you choose `y`.

Initialization updates this directory in place: module paths, imports, package names, facade, commands, configuration, migrations, tests, and workbench. It replaces this README with your package's README and removes the one-time initializer and template files. The directory name stays as chosen when cloning.

### 3. Run the example application

From the package root:

```sh
go run -C workbench ./cmd/workbench serve
```

This prepares dependencies, creates the workbench environment, generates a missing application key, and starts Goravel with Air live reload. Existing settings and keys are preserved. Open [http://127.0.0.1:3000/example?name=Ada](http://127.0.0.1:3000/example?name=Ada) to see:

```json
{"message":"Hello, Ada!"}
```

The route uses your Go identifier: `example` gives `/example`. Save package or workbench changes, wait for the rebuild, then refresh the browser. Air is prepared automatically. Stop with Ctrl-C. Use `setup` to prepare without starting, or `serve --no-watch` to build and run once.

## Optional initializer flags

Flags can prefill the questions; you can still edit the answers:

```sh
go run ./cmd/configure --owner acme --name goravel-example
```

For scripts, add `--yes` to apply without questions:

```sh
go run ./cmd/configure --yes --owner acme --name goravel-example
```

Use your own owner in place of `acme`. Optional flags include `--package`, `--description`, `--author`, and `--with-migrations`. `--module` supports a custom module host or a `/v2` suffix instead of `--owner` and `--name`. `--output ../another-directory` creates a separate package when needed; the default is in place. Add `--dry-run` to preview without writing, or run `go run ./cmd/configure --help` for all options. Terminal colors respect `NO_COLOR`.

For compatibility, a complete `--module` + `--package` + `--in-place` or `--output` command also runs without questions. Add `--interactive` to review those values in the wizard.

## What you build

For `goravel-example` with the identifier `example`:

| Part | Generated identity |
| --- | --- |
| Go module | `github.com/acme/goravel-example` |
| Provider | `example.ServiceProvider` |
| Facade | `facades.Example()` |
| Configuration | `example.*` and `config/example.go` |
| Artisan commands | `example:greet` and `example:publish` |
| Published provider | `app/providers/example_service_provider.go` |
| Published stubs | `stubs/example/` |
| Example migration and model | `CreateExampleRecords` and `ExampleRecord` |

After the provider is registered, application code can use the package facade:

```go
import "github.com/acme/goravel-example/facades"

message, err := facades.Example().Greet("Ada")
```

The workbench demonstrates the full application flow: route → controller → application service → `app/facades` wrapper → package facade → Goravel container. Its ORM model is exercised against SQLite after the example migration.

## Project layout

Build package features in `core/`. The workbench and consuming applications keep their normal `app/` directories. Keep the root provider and public API small; the workbench is a separate consuming application. [Package architecture](docs/ARCHITECTURE.md) explains where models, actions, queries, HTTP components, frontend resources, and tests belong, and where each is registered.

| Location | Purpose |
| --- | --- |
| `core/services/`, `config/`, `contracts/` | Package behavior and configurable public API |
| `core/providers/`, `facades/`, `core/console/commands/` | Native Goravel integration |
| `core/models/`, `core/actions/`, `core/queries/` | Package persistence and use cases |
| `core/http/`, `routes/` | Package controllers, requests, responses, middleware, and opt-in routes |
| `package.go`, `service_provider.go` | Thin public API and native installation entry |
| `database/`, `resources/`, `setup/`, `internal/` | Migrations, publishable files, installation, and private implementation |
| `workbench/` | Consuming Goravel app, application examples, development command, and its tests and CI script |
| `tests/unit/`, `tests/feature/`, `tests/e2e/` | Package behavior, native integration, and installation/publishing against a consuming app |
| `cmd/configure/`, `template.json`, `tests/generation/` | Template authoring; removed during initialization |
| `.github/workflows/` | GitHub Actions entry point; delegates workbench checks to `workbench/ci/verify.sh` |

Package configuration merges per key with application values. Published stubs take precedence per file; missing files use the bundled default. Published providers and migrations are selected through native source registration. See [publishing and overrides](docs/PUBLISHING.md) for commands and behavior.

## Test and publish

The package and workbench have separate verification commands:

```sh
make verify
make -C workbench verify
```

Make and Bash are needed for these shortcuts; [Testing](docs/TESTING.md) includes direct Go commands. Race tests also need a supported C toolchain. These checks run locally without GitHub Actions. The optional hosted workflow covers Linux, macOS, and Windows; private repositories opt in with `ENABLE_HOSTED_CI=true`.

Installing a generated package into an application excludes its workbench and Air tool module. The normal Go source download still includes package tests, documentation, and native installation/publication assets. [Distribution checks](docs/RELEASING.md#what-a-consuming-application-receives) verify the actual module ZIP and a fresh Goravel installation.

If you cloned the upstream skeleton directly, create your own GitHub repository and point `origin` to it before pushing:

```sh
git remote set-url origin https://github.com/acme/goravel-example.git
git add .
git commit -m "Initialize package"
git push -u origin HEAD
```

Replace `acme/goravel-example` with your repository. A repository created with **Use this template** already has its own remote. The initializer leaves Git configuration and history untouched.

## Guides

- [Upgrading from the previous layout](docs/UPGRADING.md)
- [Package architecture and registration](docs/ARCHITECTURE.md)
- [Workbench application](workbench/README.md)
- [Frontend packages: views, templ, and Inertia](docs/FRONTEND.md)
- [Configuration and service replacement](docs/CONFIGURATION.md)
- [Installation, publishing, and application overrides](docs/PUBLISHING.md)
- [Extending the package](docs/EXTENDING.md)
- [Testing](docs/TESTING.md) · [Releasing](docs/RELEASING.md)

[MIT license](LICENSE).

## Package families and delivery design (in development)

Gorazana is evolving this skeleton into a configurable package factory. The generator now accepts `--family` and `--delivery` values and validates combinations, but **only `framework/hybrid` produces source today**. Other profiles are explicitly rejected until each is implemented and tested; selecting a profile is not a shortcut to a finished installer. The interactive wizard also displays these choices.

```sh
go run ./cmd/configure --yes --owner gorazana --name media --family framework --delivery hybrid --dry-run
```

Package families: `library`, `framework`, `api`, `admin`, `domain`, `adapter`, `tool`. Delivery modes: `embedded`, `hybrid`, `application-owned`. Read [universal package architecture](docs/UNIVERSAL_PACKAGE_ARCHITECTURE.md) for the distinct resource, ownership and lifecycle requirements. Migrations, provider publishing, stubs, host source export, frontend adapters and updates must remain separate choices, and no unsupported combination should be treated as shipped.

## Author-configurable publication groups and native requirements

The generator accepts independent choices for framework contracts and resources that a consumer can publish. Selection is a package-author decision; it does not install a second caching, logging or authentication implementation.

```bash
go run ./cmd/configure --yes \
  --owner gorazana --name media --package media \
  --family framework --delivery hybrid \
  --native log,cache,orm,storage,queue \
  --publish config,provider,stubs,migrations \
  --with-migrations \
  --output ../media --dry-run
```

Use `--publish none` for no native publishing groups. The options `--with-migrations` and `--publish migrations` are distinct: one controls bundled default migration integration, and the other permits users to publish migration source. Publishing **never runs migrations**.

New output includes `package.gorazana.json` to declare family, delivery mode, native contract needs, and author-selected publication groups. Existing Goravel integration is preserved, including optional host-owned provider factories. The currently working output families are `framework/hybrid` and the minimal `library/embedded`; other profiles remain blocked until implemented and proven against real consumer applications.

## GitHub lifecycle

Generated packages include documentation, contribution and security policies, GitHub issue/PR templates, Dependabot configuration, opt-in CI and a manual gated release workflow. Release automation is **disabled** until the package repository has a trusted runner, successful acceptance results and `RELEASE_READY=true`.

See [CI and publishing runbook](docs/CI_RELEASE_RUNBOOK.md), [native Goravel capability integration](docs/NATIVE_GORAVEL_CAPABILITIES.md), and [universal package architecture](docs/UNIVERSAL_PACKAGE_ARCHITECTURE.md).
