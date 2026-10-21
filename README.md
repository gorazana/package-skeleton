# Goravel Package Skeleton

A configurable **Goravel extension package** template, with a real Goravel development workbench. It uses the framework's service providers, container, Artisan, package setup, resource publication and migration APIs. Laravel and Spatie informed the authoring workflow; Goravel defines the integration contract.

## Start here: create `goravel-defender`

Use this repository to **generate a new package directory**. You choose the GitHub module path and Go package name once; the configurator updates the package, setup code, tests, documentation and workbench together. After generation, develop your feature in the new directory.

This walkthrough creates `github.com/elcomware/goravel-defender`, with the Go package name `defender`. Substitute your own names when creating another package.

### 1. Download the skeleton to your computer

You need **Go 1.25 or later**, Git, and the GitHub CLI (`gh`) for the clone/push examples. `make` is used for the combined verification command. The verified framework baseline is Goravel **v1.18.0**.

On Linux, `make verify` also needs cgo enabled and a C compiler such as GCC or Clang because it runs Go's race detector.

This repository is currently private. Your GitHub CLI must use an account with access. If `elcomware` is already an authenticated account, select it with `gh auth switch --user elcomware`; otherwise sign in with `gh auth login`.

In a terminal on your computer:

```sh
mkdir -p ~/Development/goland/goravel-packages
cd ~/Development/goland/goravel-packages
gh repo clone elcomware/goravel-package-skeleton
cd goravel-package-skeleton
```

On Elcomware's Linux computer, this places the clone at `/home/elcomware/Development/goland/goravel-packages/goravel-package-skeleton`. If you already cloned it, open that directory instead of cloning again.

### 2. Generate your package with its own names

Run the following **from the `goravel-package-skeleton` directory**. First preview the operation:

```sh
go run ./cmd/configure \
  --module github.com/elcomware/goravel-defender \
  --package defender \
  --output ../goravel-defender \
  --description "Security tools for Goravel applications" \
  --author "Elcomware" \
  --dry-run
```

The command prints a JSON summary and file list. `--dry-run` creates no files. To actually create the package, run the same command **without `--dry-run`**:

```sh
go run ./cmd/configure \
  --module github.com/elcomware/goravel-defender \
  --package defender \
  --output ../goravel-defender \
  --description "Security tools for Goravel applications" \
  --author "Elcomware"
```

| Argument | What you are choosing |
| --- | --- |
| `--module github.com/elcomware/goravel-defender` | Your future repository's Go import path. The GitHub repository does not have to exist yet. |
| `--package defender` | The Go identifier used by the root package, such as `defender.Resolve(app)`. Use `defender`, because Go package identifiers cannot contain hyphens. |
| `--output ../goravel-defender` | A new sibling directory for the generated package. |
| `--description`, `--author` | Metadata for the generated README. |
| `--with-migrations` | Optional: enable bundled example migration registration on package installation. It never runs a database migration. |

The output directory must **not already exist**, and its parent must exist. Do not create `goravel-defender` with `mkdir` first. The configurator leaves the skeleton clone unchanged, does not copy its Git history, and does not create a GitHub repository.

GitHub's **Use this template** button copies repository files. The configurator is the step that changes Go identities; changing a repository name alone does not update the module, imports or setup code.

### 3. Open the generated package

```sh
cd ../goravel-defender
```

Open this `goravel-defender` directory in GoLand. You now have two separate directories:

| Directory | Purpose |
| --- | --- |
| `goravel-package-skeleton/` | Keep this as the generator for future packages. |
| `goravel-defender/` | Develop, test and commit your Defender package here. |

These names are already changed in the generated package:

| Item | Generated Defender identity |
| --- | --- |
| Root `go.mod` and internal imports | `github.com/elcomware/goravel-defender` |
| Root Go package | `package defender` |
| Package setup | Imports and registers the Defender package |
| Published configuration and keys | `config/defender.go`, `defender.*` |
| Example environment keys | `DEFENDER_ENABLED`, `DEFENDER_GREETING` |
| Artisan commands | `defender:greet`, `defender:publish` |
| Publication tags | `defender-config`, `defender-provider`, `defender-stubs`, `defender-migrations` |
| Published application provider | `DefenderServiceProvider` in `app/providers/defender_service_provider.go` |
| Example migration | `CreateDefenderRecords` in `create_defender_records.go` |
| Workbench module | `github.com/elcomware/goravel-defender/workbench`, with a local replacement pointing to `..` |

You do not need to search and replace `skeleton` manually. The root provider keeps the conventional type name `ServiceProvider`; applications refer to it as `defender.ServiceProvider`. The application-owned provider produced by publishing is named `DefenderServiceProvider`.

### 4. Test it in its included Goravel application

From the **generated `goravel-defender` root**, verify the package and its workbench:

```sh
make verify
```

Then run its development application:

```sh
cd workbench
cp .env.example .env
go mod download
go run . artisan key:generate
go run . artisan defender:greet Ada
go run .
```

The example command prints `Hello, Ada!`. While the server is running, open `http://127.0.0.1:3000/defender?name=Ada` or run this in a second terminal:

```sh
curl 'http://127.0.0.1:3000/defender?name=Ada'
# {"message":"Hello, Ada!"}
```

The workbench boots the real Goravel framework with the official Gin and SQLite adapters. Its local `replace github.com/elcomware/goravel-defender => ..` means it uses your package source immediately on the next build. No GitHub push, release, separate Goravel project or separate workbench installation is required to begin development. Stop the server with Ctrl-C.

The greeting is sample behavior. Generation sets up the package identity and integration; you still implement Defender's security features. Start with `contracts/service.go`, `service.go`, `options.go`, `service_provider.go` and `commands/`, then exercise those changes through `workbench/`. See [Extending a generated package](docs/EXTENDING.md).

### 5. Put your new package in its own GitHub repository

When you are ready to save the generated package to GitHub, run these commands **from `goravel-defender`**, not from the skeleton or workbench:

```sh
cd ~/Development/goland/goravel-packages/goravel-defender
git init -b main
git add .
git commit -m "Create Goravel Defender package"
gh repo create elcomware/goravel-defender --private --source=. --remote=origin --push
```

This creates a separate private repository and pushes your first commit. If you already created an empty repository at that address, use `git remote add origin https://github.com/elcomware/goravel-defender.git` and `git push -u origin main` instead of `gh repo create`. The included GitHub Actions workflow verifies the new package after pushing.

### 6. Install Defender into another Goravel application

Once the new repository is available, run this **from the consuming Goravel application's root**:

```sh
go run . artisan package:install github.com/elcomware/goravel-defender@main
go run . artisan defender:greet Ada
```

Use a tagged version in place of `@main` when you release the package. For a private repository, the Go toolchain also needs your normal Git credentials and an appropriate `GOPRIVATE` setting. Local workbench development above does not require fetching Defender from GitHub.

Goravel's native setup registers the package provider in the application's bootstrap. Published configuration and stubs are optional: package defaults work before publication. See [Publishing and installation](docs/PUBLISHING.md) for source synchronization and migration registration.

## Customize the application

These commands continue the generated **Defender** example, from its workbench or another host application:

```sh
go run . artisan defender:publish --tag=config
go run . artisan defender:publish --tag=stubs
go run . artisan defender:publish --tag=provider
```

| Resource | Application ownership and precedence |
| --- | --- |
| Configuration | Published `config/defender.go` loads through ordinary Goravel configuration. Each provided key overrides its package default. |
| Stubs | Published `stubs/defender/greeting.stub` is read first. An absent file falls back to the embedded package file. |
| Provider | Published `app/providers/defender_service_provider.go` replaces the bundled provider registration after synchronization and rebuild. |
| Migrations | Published migration source replaces the bundled registration when enabled; publication does not execute database changes. |
| Service | The application can replace the package's `contracts.Service` binding or provide a provider factory. |

Existing application files are preserved by default. `--force` deliberately replaces the selected published files. `--tag=all` includes config, provider and stubs, plus migrations when the generated migration feature is enabled. `--tag=migrations` is an explicit opt-in.

Goravel's own publishing command is also supported:

```sh
go run . artisan vendor:publish --package=github.com/elcomware/goravel-defender --tag=defender-config
```

After publishing Go providers or migrations directly through `vendor:publish`, rerun native `package:install` for that package to synchronize registrations, then rebuild. The package-specific publish command performs both steps in one operation.

## Try the skeleton itself

To inspect this template before generating anything, its own `workbench/` is runnable too. Follow [workbench/README.md](workbench/README.md) from this repository. The template's example uses the `skeleton:*` command prefix and `/skeleton` route; a generated package uses its chosen package name, such as `defender:*` and `/defender`.

## Repository map

| Path | Responsibility |
| --- | --- |
| `service_provider.go` | Native container binding, publication groups and Artisan commands |
| `options.go`, `service.go`, `contracts/` | Typed, replaceable example package behavior |
| `setup/` | Native `package:install` / `package:uninstall` entry point |
| `commands/` | Package Artisan commands |
| `resources/publish/` | Application config/provider source templates |
| `internal/resources/` | Embedded stubs and application-first resource resolution |
| `internal/installation/` | Native AST wiring and published-source selection |
| `database/migrations/` | Optional native migration example |
| `workbench/` | A real consuming Goravel application with HTTP and SQLite |
| `cmd/configure/`, `internal/scaffold/` | Template authoring command and manifest-driven generation |
| `tests/integration/` | Actual host install/publish/override/uninstall acceptance |

## Developer guides

- [Configuration and overrides](docs/CONFIGURATION.md)
- [Publishing and installation](docs/PUBLISHING.md)
- [Extending a generated package](docs/EXTENDING.md)
- [Testing and evidence](docs/TESTING.md)
- [Initial verification record](docs/VERIFICATION.md)
- [Optional Goravel Inertia](docs/INERTIA.md)
- [Releases](docs/RELEASING.md)
- [Research and verified upstream sources](docs/research/GORAVEL_PACKAGE_FOUNDATION.md)

The workbench is included directly in this first template. A standalone `goravel-workbench` package is a possible later extraction; it is not an assumed third-party dependency.
