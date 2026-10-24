#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
[[ -f workbench/go.mod ]] || { echo 'This package has no nested Goravel workbench module' >&2; exit 2; }
export GOWORK=off
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
mkdir -p coverage
(cd workbench && "${GO:-go}" test -parallel=2 -timeout=20m -count=1 -covermode=atomic -coverpkg=./... -coverprofile=../coverage/workbench.out ./...)
"${GO:-go}" -C workbench tool cover -func=../coverage/workbench.out | tee coverage/workbench-summary.txt
"${GO:-go}" -C workbench tool cover -html=../coverage/workbench.out -o ../coverage/workbench.html
"${PYTHON:-python3}" scripts/coverage/report.py coverage/workbench.out coverage/workbench.json coverage/workbench.md --scope workbench
if [[ "${COVERAGE_NO_GATE:-0}" != 1 ]]; then
  "${PYTHON:-python3}" scripts/coverage/gate.py coverage/workbench.json --baseline .coverage-workbench-baseline.json
fi
