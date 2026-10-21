# Package authoring experience revision

## Intent and design

Make this a clear, reusable Goravel package template: a short public guide, an owner-first initializer, a conventional package facade, and an independently runnable Goravel application in `workbench/`. The user has requested implementation and direct GitHub delivery. Preserve their already-generated local package and its uncommitted work.

The wizard asks for a GitHub owner and repository separately, derives the module, then asks for the Go identifier and optional metadata/migrations. It displays a short identity summary and `y/N/e` confirmation. Empty confirmation explicitly cancels. Full module paths remain an advanced option, and existing scripted initialization remains supported. No-argument initialization needs no flags. Supplied flags can prefill the wizard; explicit automation skips interaction only with complete validated identity. All generated identities derive consistently from the selected module/repository and identifier.

Package implementation belongs in its own `app/` tree: providers, services, console commands, models, actions, queries and HTTP components. `config/`, `routes/`, `database/` and `resources/` own their native concerns. The root keeps a thin public API and native provider entry point. Workbench application files, command, tests and verification scripts stay in `workbench/`. GitHub Actions' entry point must remain in `.github/workflows/`; it delegates workbench checks to the workbench-owned script. The normal development command from the package root becomes `go run -C workbench ./cmd/workbench serve`.

The package exposes `facades.Skeleton()` (renamed during generation) backed by Goravel's current container. The workbench demonstrates an `app/facades` wrapper, an application service used by its controller, and a native ORM model exercised against the example SQLite migration. Avoid duplicate global service caches and unused empty layers.

Root and generated READMEs are concise, generic and task-oriented. Use `goravel-example`, `example` and `acme` for examples. Omit machine paths, account-switching recipes, private-repository status and development-history narration. Keep detailed publishing/override material in focused guides.

## Implementation plan

1. [x] Revise `cmd/configure` and meaningful wizard tests: owner/repository prompts, coherent derivation, `y/N/e`, concise summary, plain and prefilled flows, cancellation, scripted compatibility.
2. [x] Move `cmd/workbench` into `workbench/cmd/workbench`, adapt workspace discovery/help, and retain real setup/key/server behavior. Add workbench-owned verification commands and split root/workbench Make targets and CI delegation.
3. [x] Add package facade and real `workbench/app/{facades,services,models,providers}` examples, with container override, HTTP, Artisan and SQLite model tests.
4. [x] Update template manifest/renaming coverage and generated acceptance checks; organize package commands conventionally without changing native publication behavior.
5. [x] Rewrite root/package/workbench README and reconcile detailed guides with the new command and facade usage.
6. [x] Independently review changes; run package and workbench verification, generated in-place/copy acceptance, and one terminal first-run example.
7. [ ] Commit and fast-forward push to GitHub; verify exact-commit CI and report the distinction between upstream template and the user's already-generated local package.

## Constraints and review focus

- Goravel v1.18.0 and Go 1.25 minimum; standard library for authoring and workbench helpers.
- Keep native configuration, provider, migration and stub publication with application overrides.
- Do not erase or reset the user's dirty generated checkout. Do not rewrite Git history or change visibility.
- Directory name and Go module identity are distinct; success must state the actual resulting identity. Initialization changes the current directory's contents, and clone examples choose the desired directory name explicitly.
- Retain arbitrary module hosts and `/v2` paths for scripted usage; distinguish GitHub prompts from advanced module paths.
- Runtime tests must prove actual facade/container overrides and ORM use, not just folder presence.
- CI must remain discoverable by GitHub; workbench logic belongs under workbench, with only the required repository entry point outside.

## Expanded package architecture requirement

The user clarified that the skeleton must remain clear as authentication, tenancy, and frontend-heavy packages grow. Implement package-owned app directories with actual examples, and document registration, dependency direction, nested configuration and test boundaries.

8. [x] Move service/options/provider implementation into `app/services`, `config`, and `app/providers`, retaining a thin native root API. Share typed container resolution below both provider and facade to prevent import cycles.
9. [x] Add an opt-in native package HTTP route/controller/request/response with configured middleware and clear headless behavior; demonstrate it in the workbench.
10. [x] Put the example ORM model in the package, with a real create action and lookup query exercised by the workbench's SQLite migration scenario.
11. [x] Put editable config sources in `config/`, bundled stubs in `resources/stubs`, and retain embedded runtime fallback. Add conventional frontend/database extension locations with precise guidance.
12. [x] Add architecture/registration/testing recipes and optional native-view, templ, and Inertia guidance; do not claim optional frontend/browser coverage as implemented.

## Local verification checkpoint

Implementation and independent review are complete. Package and workbench verification passed on Go 1.26.10. A fresh no-flags in-place initialization, one-command live HTTP start, cancellation, and repeat setup passed on Go 1.25.0. Delivery is tracked by the resulting GitHub commit and its exact-commit Actions run. See [verification evidence](../../VERIFICATION.md).
