# Package identity and coverage implementation plan

Goal: generated packages use their configured Go identity in domain file names, ship readable self-contained coverage reports, and give authors one clear path from configuration to consuming applications.

Architecture: use the existing identity transformer by naming template files with the source identity (`skeleton`). Keep the public Service/New/Resolve APIs and greeting example behavior. Retain opt-in components, native Goravel configuration and installation contracts.

1. Add generation regressions for settings, billing, audit_log, greeting and parcel_ package names, including manifest paths, documentation, optional components and in-place removal. Confirm failures. Rename identity-bearing sample template files and update internal references and existing acceptance expectations. Run generator and fast suite.
2. Independently improve coverage HTML for root/workbench/library without new dependencies. Preserve source coverage navigation and accurate metrics, show summaries, readable source and responsive layouts. Test HTML output, escaping and all generated distributions, then visually inspect rendered output.
3. Add concise author/consumer guidance showing file naming, domain extension points, config/override/lifecycle precedence, setup and validation commands. Keep all profile READMEs clear.
4. Run repository verification, root/workbench coverage gates and real fresh clone/configure checks with assorted identities. Review complete diff, commit only authorized work to main, push and verify remote revision.

Constraints: preserve unrelated local publish_test.go formatting edit; no force push; no new mandatory frameworks/drivers. Main is explicitly authorized by the user. Generator/coverage independent work may run concurrently under dispatching-parallel-agents; final fresh reviewer under requesting-code-review.


## Additional reported defects (same authorized main change)

5. Make coverprofile authoritative with a package-level closure regression; preserve toolchain selection and test copied embedded assets in the migration consumer.
6. Replace singleton migration and hardcoded resource handling with metadata collections, generic lifecycle tests and a constructor registry. Exercise empty and multiple collections plus import-alias collisions.
7. Add `--no-example` foundation output with native lifecycle/configuration and compile/test it after real configuration.
8. Include isolated root SQLite testing and safe provider application fixtures; add transactional/concurrent/fault tests and guard runtime distribution boundaries.
9. Add JSON POST parsing/validation and body-cache guidance; improve container/setup behavioral coverage. Verify focused failures before fixes, then combined suites and fresh clones before push.

## Final verification evidence

The final root coverage is 92.22% (3973/4308), above the unchanged 91.24% floor. Workbench coverage is 85.75% (325/379), above its unchanged 85.02% floor. Setup reaches 80.65%; container resolution reaches 100%. Neither scope has reached the 95% target.

The combined coverage unit command hit its 45-minute deadline in the two remaining framework delivery cases. The buffered output also exposed library-toolkit and database-free installer-fixture regressions; both were fixed. Both generated coverage toolkits and the unfinished framework cases then passed isolated reruns. Their atomic counters were merged with the initial counters, followed by successful native consumer integration, real terminal sessions, and the root gate. Workbench's complete coverage command passed separately. The report records this split execution; this is not a claim of one passing `make coverage-all` or `make verify` invocation.

Other checks: focused race tests for installer/resource/ownership/migration/HTTP/provider/container/setup/public API behavior; real SQLite transaction, database-fault and concurrent-writer tests; all eleven real JSON cases; generated foundation health/lifecycle, publication selection and in-place cleanup; exact generated go.mod/go.sum tidiness for full/API/adapter/tool/foundation; Python coverage/release suites; formatting and vet. Fresh remote-clone identity/profile checks follow the authorized main push.
