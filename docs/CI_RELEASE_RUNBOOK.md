# CI, GitHub setup and publishing runbook

This package skeleton includes **Go workbench CI, release workflows, Dependabot, issue and PR templates, contribution policy and security policy**. Generated framework packages inherit these files. Minimal embedded libraries receive a smaller Go-only CI and release workflow.

## GitHub repository setup (after creating a new repository)

1. Add repository topics such as `goravel`, `golang`, `gorazana`, and its relevant family.
2. Set description, website, SPDX license, license expectations, and visibility deliberately. Keep incomplete work private.
3. Enable Issues, Dependabot alerts/updates and secret scanning where available.
4. Enable branch protection/rulesets on `main`: require PR reviews and **actual successful** checks. A skipped check is not evidence of passing tests.
5. Use environment permissions and least-privilege workflow tokens. Do not store cloud provider secrets in source code.
6. Register a self-hosted runner for this organization or repository with labels `self-hosted`, `linux`, `x64`, `gorazana`. The existing `elcomware` runner installations are **not** automatically transferred.
7. Set repository Actions variable `ENABLE_SELF_HOSTED_CI=true` **only after** the runner is online.
8. Leave `RELEASE_READY` unset/false until the package's consumer-installation and upgrade checks are green.

## Runner requirements

Linux x64, Git, Bash, Go 1.25+ (local toolchain), Python 3, C compiler for `-race`, and GitHub CLI (`gh`) for publishing. Use ephemeral runners or isolated workspaces, least privileges and no access to production secrets on PR jobs. Restrict self-hosted PR execution to trusted same-repository branches.

## CI evidence levels

| Gate | Command / source | Status requirements |
| --- | --- | --- |
| Format | `gofmt -l` | Zero unformatted files |
| Go compilation/unit/race | `go test -race -count=1 ./...` | Green |
| Static checks | `go vet ./...` | Green |
| Native setup & publish | `go test -tags=integration -count=1 ./tests/e2e` | Green |
| Consuming Goravel workbench | `bash workbench/ci/verify.sh` | Green |
| Go modules | `go mod tidy` + Git diff | No drift |
| Generator families and delivery | profile fixture tests, real package smoke tests | Green for each advertised mode |
| SQLite | native workbench tests | Green where applicable |
| PostgreSQL | provisioned PostgreSQL 16, migrator/transactions tests | **Separate gated runtime; not implied by default CI** |
| Frontend | Node/Vue/TypeScript/Vite/Playwright | **Not run for backend-only families** |
| Windows/macOS | hosted matrix when enabled, or separate trusted runners | Not implied by Linux CI |
| Release consumer | new clean Goravel app + tagged Go module (private repository authentication if needed) | Must pass before `RELEASE_READY=true` |
| Security | dependency/secret alerts, review and relevant authorization tests | No unresolved critical findings |

Never say “all green” based on skipped jobs.

## How to run local checks

```sh
make verify
make -C workbench verify
bash scripts/ci/verify-release.sh
```

Review `go.mod` and `go.sum` after tidy, and inspect changed files before commit.

## Publishing stable versions

The included `.github/workflows/publish.yml` is intentionally **manual and gated**. It does not publish on a push, merged PR or tag push. After the package's tests and publication contract have passed, set `RELEASE_READY=true` in repository Actions variables, then dispatch **Publish verified package** on `main` with a new `vMAJOR.MINOR.PATCH` version and confirmation `RELEASE`. It:

1. Checks the branch and release intent and refuses an existing tag.
2. Re-runs source, workbench and integration verification on the trusted runner.
3. Refuses detected module drift.
4. Creates an annotated tag and a GitHub Release with generated notes.

The action assumes the GitHub repository is configured to allow actions to create tags and releases. Only published packages should enable this action. For Go v2+ major releases, the module path and `/v2` semantic import-version suffix must be adjusted appropriately.

GitHub can enforce [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases); enable this in repository or organization settings if available. Tags/releases alone do not make private Go modules publicly downloadable. Public consumers require public repositories or appropriate GitHub authentication.

## Security of user-owned published resources

The skeleton prefers native Goravel `vendor:publish` and package setup. Generated publication flags only expose author-enabled resource groups. Application-owned files and user edits are not silently overwritten by the new ownership planner. That planner is currently **read-only**; the native publisher retains its existing `--force` behavior and cannot claim transactional rollback until a dedicated implementation and integration tests are complete.

## Required additional runtime evidence

PostgreSQL 16, Windows/macOS package consumers, install/uninstall/upgrade with existing user files, private-module authentication, and actual browser UI workflows must each produce their own logs. Put those results in `docs/VERIFICATION.md` (or its successor evidence ledger) and link the CI runs in PRs.
