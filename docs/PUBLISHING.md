# Native installation, publishing and source ownership

Use the package's generated `package.gorazana.json` as its exact capability declaration. Examples below use `skeleton`; generation substitutes the real identifier. Native Goravel contracts, configured paths and source modifiers are retained.

## Install and register

```sh
go run . artisan package:install github.com/gorazana/package-skeleton@main
```

Use the generated module and a release tag in a real application. The managed provider is `skeleton.ServiceProvider`. Installation supports the modern `foundation.Setup().WithProviders(...)` layout and the supported legacy provider list. Modern migration wiring is required for migration registration. Unsupported customized bootstrap expressions fail explicitly; they are not guessed.

The host owns cache, log, auth, queue, storage and database drivers. The provider binds a lazy service; it does not open a package-owned database. `--with-migrations` on the generator opts into registration only. Schema execution always remains a separate host operation.

## Publish selected resources

```sh
go run . artisan skeleton:publish --interactive
go run . artisan skeleton:publish --tag=config --dry-run --json
go run . artisan skeleton:publish --tag=config --yes
go run . artisan skeleton:publish --tag=provider --yes
go run . artisan skeleton:publish --tag=stubs --yes
go run . artisan skeleton:publish --tag=migrations --yes
```

Only author-enabled groups can be published. Embedded delivery exposes none. `all` includes enabled configuration/provider/stubs, plus migrations when default migration registration is opted in. The explicit `migrations` tag remains available when the author allows publication but default registration is off.

| Group | Default application target | Behaviour |
| --- | --- | --- |
| config | `config/skeleton.go` | Per-key overrides; missing keys use package defaults |
| provider | `app/providers/skeleton_service_provider.go` | Application provider replaces the bundled registration |
| stubs | `stubs/skeleton/` | Per-file application override, then embedded fallback |
| migrations | `database/migrations/create_skeleton_records.go` | Published migration replaces the bundled registration |

Targets respect native host path configuration. A published provider may embed the root provider; existing factory callbacks and other supported initializer expressions are preserved. Conflicting configured provider instances are rejected rather than silently collapsed. Source changes require recompilation.

## Updates and provenance

The wrapper stages resources and native bootstrap edits, validates Go source and registration, then applies them as one recoverable source transaction. It records hashes in `.gorazana/packages/skeleton.json`.

Default publishing preserves existing application files. `--update` updates previously tracked, unmodified resources and aborts on local edits. `--force` is an explicit overwrite of selected files, never a way to reclaim an application-owned source tree. A pre-existing identical file is not silently adopted as package-owned. Unselected resource ledger entries are preserved.

`--dry-run` validates and previews without committing application files. Changed files are checked again at apply time; changes made since preview cause an error. Symlinks, escaping paths, reserved metadata targets, case collisions and malformed resource ledgers are refused.

Direct Goravel `vendor:publish` is still registered for enabled groups, but it bypasses the ownership ledger and transaction safeguards. Prefer the package-specific wrapper for managed updates.

## Complete source adoption

When the author enables source ownership:

```sh
go run . artisan skeleton:adopt --dry-run --json
go run . artisan skeleton:adopt --yes
# Optional new directory inside the host source tree:
go run . artisan skeleton:adopt --path modules/skeleton --yes
```

Adoption copies the runtime implementation to a **new local Go module** and updates the host's `go.mod` replacement. This preserves the original import identity and native installation contract rather than scattering renamed files into host namespaces. A source ledger records hashes and provenance. The copied code includes the licence and relevant package tests; it excludes workbench/tool modules, Git metadata, local secrets, databases, caches and template-authoring tools.

Existing unrelated destination directories and conflicting replacements are refused. An already adopted module is recognized without overwriting customizations. Application-owned delivery performs this operation as its declared native installation strategy; hybrid and embedded packages require explicit opt-in adoption. Future upstream updates require application review and reconciliation, not an automatic overwrite by `go get`.

Ownership here is source-maintenance responsibility, not a change of copyright or licence. Keep attribution and comply with the original licence.

## Recovery and uninstall

Source transactions use an exclusive `.gorazana/setup.lock` and a private recovery journal. Their directory is mode 0700 and journal files are mode 0600 where supported; do not publish journals, which can contain previous application source. The generated gitignore excludes them.

Ordinary failures roll back checked writes. An interrupted transaction can be recovered using:

```sh
go run . artisan skeleton:publish --recover --yes
```

If a process terminated while holding the lock, first establish that no setup/publish process is running, inspect the journal and remove the stale `.gorazana/setup.lock` file. The tool does not automatically break locks because that could interrupt a live writer. Recovery refuses to overwrite subsequent user changes. Take backups and perform source maintenance exclusively; this is not a cross-process database transaction or a guarantee against hardware/power failure.

```sh
go run . artisan package:uninstall github.com/gorazana/package-skeleton
```

Uninstall removes this package's native registrations through the checked source transaction. It preserves published files, adopted source and application data. Retained source may still import the module, so `go mod tidy` can legitimately retain the dependency. No migration rollback or data deletion is executed.

Goravel 1.18's outer package command may print a setup subprocess error without a failing outer status. The package's setup process itself returns nonzero on failure. Strict automation should run the downloaded setup command directly with the native host `--main-path`, check the status and inspect resulting registrations. The safe package publication command reports its own failures directly.
