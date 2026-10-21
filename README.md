# Goravel Package Skeleton

Create configurable **Goravel extension packages** with native service providers, container bindings, Artisan commands, package installation, resource publishing and a runnable development application.

Start with this template, answer a few terminal questions, and the configurator turns the **current directory into your package**. It updates the Go identity and removes the one-time setup files. The included workbench boots the real Goravel framework and uses your local package source, so you can develop and test before publishing a release.

## Requirements

- Go **1.25 or later** and a working Go module download connection.
- Git to clone this template and manage your generated package.
- Any terminal for the initializer and workbench commands. Advanced shell examples below use Bash syntax: Bash on Linux/macOS, Git Bash on Windows, or Bash in WSL.
- Make for the optional `make verify` shortcut. Equivalent Go commands are shown below.
- For race-detector verification on Linux, cgo enabled and a C compiler such as GCC or Clang. See [Go's race-detector requirements](https://go.dev/doc/articles/race_detector#Requirements) for other platforms.

The verified framework baseline is **Goravel v1.18.0**. The workbench uses the official Gin and SQLite adapters. A global Goravel CLI installation, Node.js and an external database server are not required for the supplied example.

## Quick start

This walkthrough creates a sample package named `goravel-example`, with the Go package identifier `example`. There is one project directory throughout the normal setup flow.

The initializer asks for your package identity. **Use your own GitHub username or organization in place of the suggested `your-org`.** The new GitHub repository does not have to exist yet.

### 1. Get your package directory

**Recommended on GitHub:** click [Use this template](https://github.com/elcomware/goravel-package-skeleton/generate), create your repository as `goravel-example`, and clone **your new repository**. Replace `your-org` with the owner you selected:

```sh
git clone https://github.com/your-org/goravel-example.git
cd goravel-example
```

GitHub creates a new repository with its own history. You still run the initializer below to rename Go modules, imports, commands and configuration. [GitHub's template documentation](https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-repository-from-a-template) explains the repository creation step.

**To work locally before creating a repository**, clone the upstream skeleton directly into your chosen project folder instead:

```sh
git clone https://github.com/elcomware/goravel-package-skeleton.git goravel-example
cd goravel-example
```

This is the actual upstream URL; keep it as written. Change only the final folder name to choose another local name. This route retains the clone's Git history and remote until you change the remote in the publishing step below.

The GitHub CLI is optional. A private repository requires an account with access. If you receive `Repository not found` or `Could not resolve to a Repository`, see [Clone and access errors](#clone-and-access-errors). If you already have a clone, use that directory; a second clone is unnecessary.

### 2. Start the interactive initializer

Run one command **from your package directory**, the folder containing `template.json`:

```sh
go run ./cmd/configure
```

The terminal asks one question at a time. Press **Enter** to accept a suggested value, or type a replacement. Later suggestions follow the repository name you choose.

For the default example, the questions are:

```text
Repository name [goravel-example]:
Go module path [github.com/your-org/goravel-example]:
Go package identifier [example]:
Description [A configurable native Goravel package.]:
Author [Package contributors]:
Enable example migrations by default? [y/N]:
```

| Question | Meaning |
| --- | --- |
| Repository name | The name used to suggest your module and Go identifier, such as `goravel-example`. It does not rename the directory you are already in. |
| Go module path | Your namespace and package together, such as `github.com/your-org/goravel-example`. Replace `your-org` with your own account or organization. |
| Go package identifier | The lowercase Go name used in code, such as `example.ServiceProvider`. It cannot contain hyphens. |
| Description and author | Metadata for the generated README. All suggestions are editable. |
| Example migrations | Whether installation registers the bundled example migration by default. Choosing yes does not execute database changes. The disabled example remains available for explicit publication. |

The initializer validates your choices and shows the destination, package identity and cleanup plan. Choose **configure**, **edit**, or **cancel**. Pressing Enter at the final confirmation cancels. Nothing changes before you confirm. You can preview the whole flow without writing files:

```sh
go run ./cmd/configure --interactive --dry-run
```

On confirmation, the initializer rewrites this directory and replaces the template README with your package's README. It removes the one-time configurator, generation tests, template manifest and template research/planning documents. Your package keeps its native Goravel providers, configuration and publishing support, runtime tests, CI and development workbench. Git metadata and local workbench environment/database files are preserved.

The wizard uses color in supported terminals. Set `NO_COLOR=1` for plain output; redirected output is plain automatically. Dependency installation is handled by the workbench command in the next step.

### 3. Start the included Goravel application

Stay in the **same package directory** and run:

```sh
go run ./cmd/workbench serve
```

This command prepares the package and workbench dependencies, creates `workbench/.env` when needed, generates a missing application key, and starts the native Goravel HTTP server from the correct directory. Existing environment settings and nonempty application keys are retained on later runs. You do not need to run `go mod download`, copy environment files, or invoke `key:generate` yourself.

Open [http://127.0.0.1:3000/example?name=Ada](http://127.0.0.1:3000/example?name=Ada). The response is `{"message":"Hello, Ada!"}`. The route follows your chosen Go package identifier; for `parcel`, it is `/parcel?name=Ada`.

Stop the server with Ctrl-C. Edit the package source, then run the same command again to rebuild and start it. The workbench uses a local `replace` directive pointing to `..`; no published package release or separate workbench installation is needed.

This is a native Goravel application: `workbench/bootstrap/providers.go` already registers your package, `workbench/app/http/controllers/` contains a sample controller that resolves its service from the framework container, and `workbench/routes/web.go` exposes that controller. Configuration, native Artisan and SQLite migrations are wired into the same application and exercised by its tests.

To prepare the workbench without starting the server:

```sh
go run ./cmd/workbench setup
```

`install` is an alias for `setup`. The one-time configurator removes itself, while `cmd/workbench` remains available for development.

### 4. Develop your package

Open this directory in your editor. The greeting service and records migration are examples to replace with your package's functionality. Implement behavior in `contracts/`, `service.go`, `options.go`, `service_provider.go`, `commands/` and other appropriate Goravel directories. Exercise it through `workbench/`. See [Extending a generated package](docs/EXTENDING.md).

The configurator updates module paths, imports, package declarations, setup references, tests, documentation and the workbench together:

| Item | Result for this example |
| --- | --- |
| Root Go module | `github.com/your-org/goravel-example` |
| Root Go package | `package example` |
| Package provider | `example.ServiceProvider` |
| Configuration namespace | `example.*` |
| Example environment keys | `EXAMPLE_ENABLED`, `EXAMPLE_GREETING` |
| Artisan commands | `example:greet`, `example:publish` |
| Publication tags | `example-config`, `example-provider`, `example-stubs`, `example-migrations` |
| Published config destination | `config/example.go` |
| Published provider destination | `app/providers/example_service_provider.go`, containing `ExampleServiceProvider` |
| Published stub directory | `stubs/example` |
| Example migration | `CreateExampleRecords` in `create_example_records.go` |
| Workbench module | `github.com/your-org/goravel-example/workbench` |

Published destinations are files that the package can later copy into a consuming application. They are not all created in the generated package's root. General names such as `service_provider.go` and `ServiceProvider` remain conventional; the new Go package supplies their identity.

### 5. Verify the generated package

From the **generated package root**, run:

```sh
make verify
```

If Make is unavailable, run the checks directly from that same root:

```sh
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go test -tags=integration -count=1 ./tests/integration
(cd workbench && go vet ./... && go test -race -count=1 ./...)
```

`gofmt -l .` should print no filenames. These checks cover package behavior, native host installation/publication and the real Goravel workbench. A nested Go module is tested separately, which is why the workbench has its own command. See [Testing](docs/TESTING.md) for details.

### 6. Publish the new package to your repository

If you started with **Use this template**, your repository and `origin` remote already exist. From the package root:

```sh
git add .
git commit -m "Configure Goravel package"
git push
```

If you cloned the **upstream skeleton directly**, create an empty repository for your chosen module, select its visibility, and change the clone's remote before pushing. Replace `your-org/goravel-example` below with that repository:

```sh
git remote set-url origin https://github.com/your-org/goravel-example.git
git add .
git commit -m "Configure Goravel package"
git branch -M main
git push -u origin main
```

Your Git credentials must have permission to push. The initializer does not create a GitHub repository, change remotes or commit files. A direct clone retains upstream history; use GitHub's template flow when you want a new repository history. The included GitHub Actions workflow runs after pushing.

### 7. Install the package into a Goravel application

Once the module is available from its repository, run this **from a consuming Goravel application's root**, using your actual module path:

```sh
go run . artisan package:install github.com/your-org/goravel-example@main
go run . artisan example:greet Ada
```

`@main` selects the development branch created above. Use an actual release tag when distributing a versioned package. Private modules also need appropriate Git credentials and Go `GOPRIVATE` configuration; local workbench development does not require fetching the generated package from GitHub.

Native setup registers the package provider in the application's source. See [Publishing and installation](docs/PUBLISHING.md) for supported bootstrap layouts, provider selection and migration registration.

## Configure and publish application overrides

From the generated package's workbench or another consuming application:

```sh
go run . artisan example:publish --tag=config
go run . artisan example:publish --tag=provider
go run . artisan example:publish --tag=stubs
```

| Resource | Application precedence |
| --- | --- |
| Configuration | Published `config/example.go` overrides individual package defaults. Missing keys retain their defaults. |
| Stubs | Published `stubs/example/greeting.stub` is read first. An absent file falls back to the embedded package file. |
| Provider | The published application provider replaces the bundled provider registration after synchronization and rebuild. |
| Migrations | Publication selects the application migration instead of the bundled copy. It does not execute migrations. |
| Service | Applications can replace the service contract's container binding or provide a provider factory. |

Existing files are preserved unless `--force` is explicitly requested. `--tag=all` includes config, provider and stubs, plus migrations when the generated migration feature is enabled. `--tag=migrations` explicitly opts into migration publication and registration.

Go configuration, providers and migrations require a rebuild or restart. Published greeting stubs are read on each call. Goravel's `vendor:publish` is also supported; when using it directly for providers or migrations, rerun package setup to synchronize source registrations. The package-specific publish command performs that synchronization. See [Configuration](docs/CONFIGURATION.md) and [Publishing](docs/PUBLISHING.md).

## Clone and access errors

GitHub may report `Repository not found` or `GraphQL: Could not resolve to a Repository` when the URL is wrong or the authenticated account cannot access a private repository. Check the URL and confirm that the repository opens in a browser using an account with access. A browser session and the GitHub CLI can use different accounts.

If you use the optional GitHub CLI, inspect its active authentication:

```sh
gh auth status --hostname github.com
```

For an account that is not signed in, use `gh auth login --hostname github.com`. With multiple stored accounts, select one that has repository access using `gh auth switch --hostname github.com --user YOUR_GITHUB_USERNAME`, replacing the placeholder with an account listed by `gh auth status`. Then verify access before cloning:

```sh
gh repo view https://github.com/elcomware/goravel-package-skeleton
gh repo clone https://github.com/elcomware/goravel-package-skeleton.git
```

To let ordinary HTTPS Git commands use the selected GitHub CLI credentials, run `gh auth setup-git --hostname github.com`. If a `GH_TOKEN` or `GITHUB_TOKEN` environment variable is set, it can take precedence over stored CLI credentials. Access to a private repository must be granted by its owner; changing clone syntax does not grant access.

See GitHub's [cloning troubleshooting guide](https://docs.github.com/en/repositories/creating-and-managing-repositories/troubleshooting-cloning-errors) and [account-switching documentation](https://cli.github.com/manual/gh_auth_switch).

## Other common questions

**Do I need to keep a separate skeleton directory?** No. The default initializer converts the current directory into your package and removes its own setup files. Use a fresh template for each new package. An optional copy mode is available below when you intentionally want to keep a reusable local skeleton.

**Does choosing a repository name rename my local folder?** No. Choose the folder name when cloning, or rename it yourself after initialization. The initializer changes the module and package identity inside the current directory.

**Why does `go run ./cmd/configure` no longer exist?** Initialization is a one-time operation. The command is removed after successful in-place configuration. Continue developing your package and use `go run ./cmd/workbench serve` to run it. Before initialization, run the configurator from the directory containing `template.json`.

**Why do raw Artisan commands fail from the package root?** The root is a Go library. Artisan runs inside a Goravel application. Use the workbench command for setup and serving; when deliberately exploring Artisan, run it from `workbench/` as shown in the workbench guide.

**Can I run this template before generating a package?** Yes. Follow [workbench/README.md](workbench/README.md) in this repository. The original template uses `skeleton:*` commands and the `/skeleton` route. Generated packages use the chosen identifier, such as `example:*` and `/example`.

## Scripted initialization and optional copy mode

Scripts and CI can supply flags and receive JSON instead of prompts. In-place initialization requires an explicit `--in-place` flag outside the interactive wizard:

```sh
go run ./cmd/configure --in-place \
  --module github.com/your-org/goravel-example \
  --package example \
  --description "A reusable Goravel package" \
  --author "Your Name"
```

To deliberately keep a reusable skeleton and generate into a separate directory, use `--output` instead of `--in-place`:

```sh
go run ./cmd/configure \
  --module github.com/your-org/goravel-example \
  --package example \
  --output ../goravel-example \
  --description "A reusable Goravel package" \
  --author "Your Name"
```

The copy destination must be new, outside the source directory, and have an existing parent. Even an empty existing destination is refused. Copy mode leaves the skeleton unchanged and does not copy its Git history.

Add `--dry-run` to either mode to validate and list the plan without writing. Add `--with-migrations` to enable bundled example migration registration. Use `--interactive` with flags to offer their values as editable suggestions; `--interactive --output ../goravel-example` also asks about the copy destination. `--in-place` and `--output` cannot be combined. Run `go run ./cmd/configure --help` for all options.

## Repository map

| Path | Responsibility |
| --- | --- |
| `service_provider.go` | Native container binding, publication groups and Artisan commands |
| `options.go`, `service.go`, `contracts/` | Configurable and replaceable example behavior |
| `setup/` | Native `package:install` and `package:uninstall` entry point |
| `commands/` | Package Artisan commands |
| `resources/publish/` | Application config/provider source templates |
| `internal/resources/` | Embedded stubs and application-first resource resolution |
| `internal/installation/` | Native source registration and published-source selection |
| `database/migrations/` | Optional native migration example |
| `workbench/` | A real consuming Goravel application with HTTP and SQLite |
| `cmd/workbench/` | One-command dependency/environment setup and native development server |
| `cmd/configure/`, `internal/scaffold/` | Template authoring command and manifest-driven generation |
| `tests/integration/` | Actual host install/publish/override/uninstall acceptance |

## Guides

- [Configuration and overrides](docs/CONFIGURATION.md)
- [Publishing and installation](docs/PUBLISHING.md)
- [Extending a generated package](docs/EXTENDING.md)
- [Testing and compatibility](docs/TESTING.md)
- [Initial verification record](docs/VERIFICATION.md)
- [Optional Goravel Inertia](docs/INERTIA.md)
- [Releasing a package](docs/RELEASING.md)
- [Research and upstream references](docs/research/GORAVEL_PACKAGE_FOUNDATION.md)

The workbench is included in the template. A standalone `goravel-workbench` package is a possible future extraction.

## License

[MIT](LICENSE).
