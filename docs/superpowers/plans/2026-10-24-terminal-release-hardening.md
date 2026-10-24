# Configurable package factory: terminal, ownership and release hardening

## Approved objective
Deliver a native-Goravel-first package factory with explicit family, optional components,
resource ownership and delivery choices; mature author and consumer terminal experiences;
reproducible tests; safe release automation. Defender and Tenancy are out of scope.

## Execution record
Base snapshot: bfb61175507c7ba4475bb4f8194cea671be96038.
Work is isolated on feat/terminal-and-release-hardening because the migration branch is
receiving concurrent commits. Reconcile rather than force-push that branch.

Ruling: application-owned delivery uses a complete local Go module with an explicit
host go.mod replacement. This preserves public imports and native Goravel installation,
prevents go get from overwriting owned source, and does not scatter untracked copies
through the host. Host bootstrap and existing provider callbacks must be preserved.

## Work sequence and acceptance
1. Establish executable baseline, repair inherited formatting/fixtures and record actual failures.
2. Separate terminal policy and collection from mutation. Add rich forms, colour policy,
   searchable checkbox selections, accessible fallback, explicit preview/confirmation,
   cancellation and automation-safe JSON. Test decisions and pseudo-terminal interactions.
3. Make family presets and optional component selection generate dependency-complete source.
   Validate native contract and publication choices. Compile each family and delivery matrix.
4. Complete source ownership adoption and safe publishing lifecycle: preview, checked writes,
   provenance, rollback on ordinary errors, no implicit database execution or user-file removal.
5. Ensure all generated profiles receive usable CI, community files and versioned release checks.
   Never run untrusted pull requests on persistent runners. Validate Go semantic import versions.
6. Run package, generated-consumer, installation, race, workbench and terminal tests. Record
   unavailable environments separately. Reconcile concurrent changes, then merge/release only
   after the exact candidate has successful required verification.

## Verification environments
The conversation sandbox initially has Go 1.23 and no network; the source needs Go 1.25+.
The dedicated self-hosted label is elcomware-goravel-package-skeleton-ci. The remote desktop
connection is not needed for that runner. Source and verification artifacts remain private.
No skipped workflow is evidence of success. No production-ready claim before passing tests.
