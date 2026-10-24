# Implementation status

The source now implements family/component-aware generation, all three framework delivery modes, independent embedded libraries, native Goravel dependency declarations, selective publication, safe source adoption, rich/plain terminal setup, checked source transactions and shared GitHub/release assets.

Supported combinations are the six framework families × three delivery modes, plus library/embedded. Admin is a backend preset with frontend extension points, not a finished UI generator. The scaffold does not implement future business packages or their database/provider-specific behaviour.

Verification is evidence-based. Use `docs/VERIFICATION.md` and the exact-commit Actions artifacts for release status. Implemented source is not automatically a released version. A skipped workflow, an environment-preparation job or an interrupted test is not a passing release check.

Defender and Tenancy remain outside this repository's migration and release operations.
