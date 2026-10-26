#!/usr/bin/env bash
# Independent coverage for the nested Goravel workbench module. It has its own
# baseline (.coverage-workbench-baseline.json) and is never combined with the
# root-module percentage.
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
if [[ ! -f workbench/go.mod ]]; then
  echo 'Not applicable: this package has no nested workbench module, so there is no workbench coverage to measure.'
  exit 0
fi
export GOWORK=off
# Preserve the caller's toolchain choice; when unset, Go uses its default policy.
GO_BIN="${GO:-go}"
PYTHON_BIN="${PYTHON:-python3}"
out=coverage
mkdir -p "$out"
rm -f "$out/workbench.out" "$out/workbench-summary.txt" "$out/workbench.html" "$out/workbench.json" "$out/workbench.md"
started="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
commit="$(git rev-parse --short=12 HEAD 2>/dev/null || echo 'not a Git checkout')"

echo "==> Workbench tests with coverage (-count=1)"
(cd workbench && "$GO_BIN" test -count=1 -timeout="${COVERAGE_TIMEOUT:-30m}" -parallel=2 -covermode=atomic -coverpkg=./... -coverprofile=../"$out"/workbench.out ./...)
"$GO_BIN" -C workbench tool cover -func=../"$out"/workbench.out > "$out/workbench-summary.txt"
"$GO_BIN" -C workbench tool cover -html=../"$out"/workbench.out -o ../"$out"/workbench.html
"$PYTHON_BIN" scripts/coverage/report.py "$out/workbench.out" "$out/workbench.json" "$out/workbench.md" \
  --scope workbench --func "$out/workbench-summary.txt" --baseline .coverage-workbench-baseline.json --html "$out/workbench.html" \
  --env "module=$("$GO_BIN" -C workbench list -m)" --env "commit=$commit" --env "go_version=$("$GO_BIN" env GOVERSION)" \
  --env "platform=$("$GO_BIN" env GOOS)/$("$GO_BIN" env GOARCH)" --env "measurement=workbench" \
  --env "command=make coverage-workbench" --env "generated_at=$started" \
  --suite "workbench module tests (go -C workbench test ./...)=passed; included" \
  --limitation "Only the workbench module's own statements are measured; package code it calls is reported by make coverage." \
  --limitation "workbench/tools/ is a separate tooling module and is not measured."
tail -n 1 "$out/workbench-summary.txt"
if [[ "${COVERAGE_NO_GATE:-0}" != 1 ]]; then
  gate=("$PYTHON_BIN" scripts/coverage/gate.py "$out/workbench.json" --baseline .coverage-workbench-baseline.json --record)
  if [[ "${COVERAGE_REQUIRE_BASELINE:-0}" == 1 ]]; then gate+=(--require); fi
  "${gate[@]}"
fi
printf 'Workbench coverage reports: %s/%s/workbench.html, workbench.md, workbench.json, workbench.out\n' "$(pwd)" "$out"
