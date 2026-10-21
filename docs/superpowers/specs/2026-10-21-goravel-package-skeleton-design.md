# Goravel package skeleton design

## Intent and authority

Build `github.com/elcomware/goravel-package-skeleton` as the reusable foundation for Elcomware's **Goravel extension packages**. The user explicitly authorized researching Goravel, Inertia, Laravel and Spatie, then creating the package in `/home/elcomware/Development/goland/goravel-packages`. Their subsequent requirements make application customization and native Goravel integration mandatory. This is a new repository; preserve all existing laptop work. Use the authenticated elcomware account for this repository without changing the active account used by other work.

## Baseline

- Go language floor 1.25.0; pin `github.com/goravel/framework v1.18.0`.
- Goravel's provider lifecycle, container, Artisan, publication, setup and AST modification APIs are authoritative. Do not recreate Laravel's runtime or a parallel framework.
- Keep Inertia optional. Its stable v1.18.0 module requires Go 1.26.1; document its actual tagged APIs and avoid executing its frontend installer during core package installation.
- Root Go package `skeleton`, binding `github.com/elcomware/goravel-package-skeleton.service`, configuration namespace `skeleton`.
- MIT license. New GitHub repository starts private and is marked as a template; no release tag is implied by a green build.

## Architecture

The repository is itself a compilable Goravel package. A small example greeting service demonstrates real configuration, dependency injection and stub overrides. The provider binds the service during Register and exposes native publishing and commands during Boot. No package-global application instance is introduced.

`setup/setup.go` implements native `package:install` and `package:uninstall`. Shared installation helpers use Goravel's `packages/modify` APIs and explicit import aliases. Support modern `bootstrap/providers.go` and legacy `config/app.go` provider registration. Modern bootstrap is the migration integration baseline.

Published config is loaded by the host's ordinary Goravel configuration boot. Per-key default values preserve unspecified defaults, and explicit false/empty values retain their documented meaning. Options include enablement, greeting, command enablement/prefix and stub override directory. A published application provider embeds the package provider and can override registration/boot behavior. The package exposes its service contract and explicit resolution API so apps can replace the implementation through the Goravel container.

Bundled stubs use `go:embed`; reads prefer the configured application directory. Missing files fall back individually. Present but unreadable or invalid overrides return errors rather than silently using defaults. Validate relative resource names and reject traversal and symlink escapes.

## Publication and selection

Publishable groups are `skeleton-config`, `skeleton-provider`, `skeleton-stubs`, and `skeleton-migrations`. Register them through `app.Publishes` so native `vendor:publish` is available. A Goravel Artisan `skeleton:publish` command publishes the selected group through native publishing and synchronizes compiled provider/migration registration. Config and stubs are preferred automatically after ordinary application config loading or the next resource read. Go provider and migration publication takes effect after rebuilding; copying Go files cannot dynamically execute them.

The synchronizer selects the application provider if its expected file exists, otherwise the bundled package provider. It keeps exactly one registration and preserves user edits. For migrations, select the published application migration when present, otherwise the bundled migration when the migration feature is enabled. The example migration feature is off by default and may be enabled in a generated package; explicitly publishing migrations opts into registration. Publication never executes a migration. Uninstall unregisters the package and its selected examples, retains published application resources, and never changes database data.

Existing files are preserved unless `--force` is explicitly requested. Validate resource choices and host structure before mutation. Surface native helper failures with nonzero command status. Document native vendor:publish followed by package:install as the equivalent wiring sequence when a user bypasses the convenience command.

## Generator

A standard-library Go CLI at `cmd/configure` generates a new package into a new destination. It accepts module path, Go package identifier, description, author, optional migration enablement and dry run. A reviewed manifest limits copied files. It changes the module, package identifiers, configuration namespace, environment prefix, publishing tags, provider names and links consistently. Preserve source; refuse existing destinations, invalid paths/names, symlinks and malformed metadata. Validate and stage output before publishing it. No implicit Git operations, network installs or test-success claims.

Generated packages retain native integration, publishing/override tests, CI, contribution/security/release guidance. Template authoring tools and research records stay in the skeleton repository.

## Verification

1. Real options, template rendering and resource fallback tests, including partial/false overrides and errors.
2. Provider tests exercise real container resolution in a fresh Goravel host subprocess. Goravel's NewApplication and container callbacks use globals, so do not pretend multiple in-process constructors isolate hosts.
3. Installation tests on temporary modern/legacy host sources: repeat install, provider publication and fallback, preserved custom config/stubs, migration selection, uninstall and actionable failures.
4. A generated package with a different module/name builds, vets and passes its own suite. Migration-enabled generation is also verified.
5. gofmt, go vet, race tests, a minimum-version build, and execution on the authorized laptop. CI carries reproducible checks.

## Workbench (explicit user addition)

Include `workbench/` as a real minimal Goravel consuming application, with a nested Go module and local replace directive pointing at the package root. It uses native bootstrap/configuration, Artisan and the official Gin HTTP driver. Include the official SQLite adapter for a local optional migration exercise. A runnable greeting endpoint and actual HTTP/SQLite tests demonstrate the application consuming package defaults and overrides. Generated packages retain the workbench and update both module paths. This is the foundation for a possible future separate `goravel-workbench` package; no such dependency is assumed to exist or installed under an invented name.

## Scope limits

This first package is a native extension authoring foundation. Routes, frontend assets, translations, queues and database drivers are documented extension points; no sample web application or database server is required for its core. Test the sample migration's registration and compile contract; actual database up/down tests require an explicit database driver fixture. Do not claim a full Inertia application or production certification.
