#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
export GOWORK=off
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
GO_BIN="${GO:-go}"
PYTHON_BIN="${PYTHON:-python3}"
mkdir -p coverage
# Root module only. Race checks run separately under make verify.
"$GO_BIN" test -parallel=2 -timeout=30m -count=1 -covermode=atomic -coverpkg=./... -coverprofile=coverage/coverage.out ./...
"$GO_BIN" tool cover -func=coverage/coverage.out | tee coverage/summary.txt
"$GO_BIN" tool cover -html=coverage/coverage.out -o coverage/index.html
"$PYTHON_BIN" scripts/coverage/report.py coverage/coverage.out coverage/report.json coverage/report.md
if [[ "${COVERAGE_NO_GATE:-0}" != 1 ]]; then
  "$PYTHON_BIN" scripts/coverage/gate.py coverage/report.json
fi
printf 'Coverage report: %s\n' "$(pwd)/coverage/index.html"
