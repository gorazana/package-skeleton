#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
bash scripts/ci/verify.sh
if [[ -n "${PACKAGE_VERSION:-}" ]]; then
  python3 scripts/release/guard.py --version "$PACKAGE_VERSION" --sha "$(git rev-parse HEAD)"
fi
git diff --exit-code
if [[ -n "$(git ls-files --others --exclude-standard)" ]]; then
  echo 'Verification left untracked source; review before publishing.' >&2
  git ls-files --others --exclude-standard
  exit 1
fi
