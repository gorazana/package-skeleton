# CI, GitHub configuration and releases

## Included in every generated profile

Issue forms, pull-request checklist, contribution/security/support guidance, code of conduct, a CODEOWNERS example, Dependabot, categorized release notes, portable Go verification and a gated manual release workflow. Pure libraries use the same verification/release scripts without nonexistent workbench paths. Repository settings and team memberships are never silently created by generation.

## Verification

Run `bash scripts/ci/verify.sh`. It validates package identity and release helpers, checks formatting, vets and race-tests the root, runs native installation tests if present, verifies the workbench if present, runs real-terminal smoke tests in the skeleton, and checks module tidiness. It works in a new generated folder before its first Git commit.

The root skeleton tests additionally create the family/delivery matrix and check generation, publishing, adoption, distribution and major-version imports. Dependencies are checked against the committed module graph. Keep Go and C build tools available on self-hosted machines.

Public repositories can use the hosted Go 1.25/current Linux and current Windows/macOS matrix. Private hosted execution is opt-in with `ENABLE_HOSTED_CI=true`. This does not imply hosted minutes are free. A skipped job is not successful verification.

## Self-hosted runners

Set `ENABLE_SELF_HOSTED_CI=true` and `SELF_HOSTED_RUNNER_LABELS` to a JSON array of the repository's actual runner labels. The generic workflow deliberately has no hardcoded Gorazana machine requirement. Only trusted push/manual events can execute on persistent self-hosted machines; external PR code must run on isolated hosted/ephemeral runners.

The skeleton has a separate repository-specific workflow for `elcomware-goravel-package-skeleton-ci`. This maintenance workflow is excluded from generated packages. Defender and Tenancy runners are unrelated and must not be changed as part of skeleton verification.

Use read-only tokens for testing and disable persisted checkout credentials. Pin action revisions, keep Dependabot updates reviewed and configure repository branch/ruleset protection through GitHub administration. Protect main and release tags, restrict bypass permissions and enable private vulnerability reporting where available.

## Release configuration

Set `RELEASE_READY=true` only after package acceptance. Set `RELEASE_RUNNER_LABELS` to a suitable trusted runner label array, or allow the hosted runner for public/opted-in repositories. Releases require GitHub CLI on the runner, Git, Bash, Python 3 and a supported Go/C toolchain. Do not run arbitrary PR code in a write-token job.

Dispatch **Verified release** from `main` with a stable or prerelease semantic version and exact confirmation `RELEASE`. The guard checks package identity, local-replacement mistakes, `/v2` major compatibility and that the tag does not exist. Tests execute in a read-only job against the exact commit. Only the subsequent publication job receives `contents: write`; it publishes at that verified SHA. Source/dependency/checksum evidence remains an Actions artifact. GitHub also creates its standard tagged source archives.

Versions are immutable. A failed publication after creation of a tag/release must be investigated; never silently overwrite a version to retry. Use a new version for corrected source. A release in a private repository stays private; the workflow does not change visibility. Go consumers of private modules need their own authorized Git access and suitable GOPRIVATE configuration. No token should be committed to a package.

## Package-specific checks

The scaffold's consumer database is SQLite. Database-backed production packages should add PostgreSQL and any promised drivers to their matrix, including migrations, rollback, transactions and concurrency. Frontend extensions need their own typecheck/build/browser checks. External providers need failure/replay/offline tests. A generated template is not a certification of those future integrations.

Use govulncheck in an online verification environment with a current Go toolchain and vulnerability database. Do not infer a security scan from a normal test pass. Likewise, a Linux result does not establish macOS/Windows runtime behaviour; retain separate evidence for each executed environment.
