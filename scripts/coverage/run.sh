#!/usr/bin/env bash
# Root-module statement coverage for this package.
#
#   unit/feature  go test -coverpkg=./... ./...        (always)
#   integration   tests/e2e real consumer processes   (when tests/e2e exists)
#
# Nested modules such as workbench/ are separate scopes (scripts/coverage/
# workbench.sh) and are never added to this percentage. Go's tooling is the
# source of truth; go tool cover -func provides an advisory function summary.
#
# Environment: COVERAGE_INTEGRATION=0 skips the integration suite (reported as
# skipped), COVERAGE_NO_GATE=1 skips the gate, COVERAGE_REQUIRE_BASELINE=1 fails
# when no baseline exists, COVERAGE_TIMEOUT overrides the 45m test timeout.
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
export GOWORK=off
# Preserve the caller's toolchain choice; when unset, Go uses its default policy.
GO_BIN="${GO:-go}"
PYTHON_BIN="${PYTHON:-python3}"
TIMEOUT="${COVERAGE_TIMEOUT:-45m}"
out=coverage
mkdir -p "$out"
rm -f "$out/unit.out" "$out/integration.out" "$out/coverage.out" "$out/summary.txt" "$out/index.html" "$out/report.json" "$out/report.md"
rm -rf "$out/integration-raw"

module="$("$GO_BIN" list -m)"
started="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
commit="$(git rev-parse --short=12 HEAD 2>/dev/null || echo 'not a Git checkout')"
if git rev-parse HEAD >/dev/null 2>&1 && [[ -n "$(git status --porcelain 2>/dev/null)" ]]; then commit="$commit (with uncommitted changes)"; fi

echo "==> Unit and feature tests with coverage (-count=1, timeout $TIMEOUT)"
"$GO_BIN" test -count=1 -timeout="$TIMEOUT" -parallel=2 -covermode=atomic -coverpkg=./... -coverprofile="$out/unit.out" ./...
suites=(--suite "unit and feature tests (go test ./...)=passed; included")
measurement=unit
terminal_suite=()
limitations=(--limitation "Nested Go modules (for example workbench/ and workbench/tools/) are separate scopes and are never added to this percentage.")
limitations+=(--limitation "Race detection runs in make test and make verify, not in this coverage run.")

cp "$out/unit.out" "$out/coverage.out"
if [[ -d tests/e2e ]]; then
  if [[ "${COVERAGE_INTEGRATION:-1}" == 0 ]]; then
    suites+=(--suite "consumer integration (tests/e2e)=SKIPPED (COVERAGE_INTEGRATION=0); not included")
    limitations+=(--limitation "The consumer integration suite was skipped; this is not release evidence.")
  else
    echo "==> Consumer integration tests with process coverage"
    mkdir -p "$out/integration-raw"
    GORAZANA_INTEGRATION_COVERDIR="$PWD/$out/integration-raw" "$GO_BIN" test -tags=integration -count=1 -timeout="$TIMEOUT" ./tests/e2e
    if [[ -f scripts/ci/terminal_smoke.py && -d cmd/configure ]] && "$PYTHON_BIN" -c 'import os, sys; sys.exit(os.name != "posix")'; then
      echo "==> Real terminal sessions of the configure binary with process coverage"
      GORAZANA_INTEGRATION_COVERDIR="$PWD/$out/integration-raw" "$PYTHON_BIN" scripts/ci/terminal_smoke.py
      terminal_suite=(--suite "real pseudo-terminal sessions (scripts/ci/terminal_smoke.py)=passed; included")
    fi
    if compgen -G "$out/integration-raw/covmeta.*" >/dev/null; then
      "$GO_BIN" tool covdata textfmt -i="$out/integration-raw" -o "$out/integration-all.out"
      # Keep only this module's statements; the temporary host application's
      # own packages are instrumented solely so Go emits process coverage.
      { echo 'mode: atomic'; awk -v prefix="$module/" 'index($0, prefix) == 1' "$out/integration-all.out"; } > "$out/integration.out"
      rm -f "$out/integration-all.out"
      tail -n +2 "$out/integration.out" >> "$out/coverage.out"
      measurement=unit+integration
      suites+=(--suite "consumer integration (tests/e2e, real setup binary and Goravel host)=passed; included" ${terminal_suite[@]+"${terminal_suite[@]}"})
    else
      suites+=(--suite "consumer integration (tests/e2e)=passed; no process coverage was recorded, not included")
    fi
  fi
else
  suites+=(--suite "consumer integration=not present in this package")
fi
if [[ -d tests/generation ]]; then
  limitations+=(--limitation "tests/generation compiles and tests generated packages in subprocesses; only the generator's in-process statements count here.")
fi
if [[ -f workbench/go.mod ]]; then
  suites+=(--suite "workbench consumer=separate scope (make coverage-workbench); not included")
fi

"$GO_BIN" tool cover -func="$out/coverage.out" > "$out/summary.txt"
"$GO_BIN" tool cover -html="$out/coverage.out" -o "$out/index.html"
"$PYTHON_BIN" scripts/coverage/report.py "$out/coverage.out" "$out/report.json" "$out/report.md" \
  --scope root --func "$out/summary.txt" --baseline .coverage-baseline.json --html "$out/index.html" \
  --env "module=$module" --env "commit=$commit" --env "go_version=$("$GO_BIN" env GOVERSION)" \
  --env "platform=$("$GO_BIN" env GOOS)/$("$GO_BIN" env GOARCH)" --env "measurement=$measurement" \
  --env "command=make coverage" --env "generated_at=$started" \
  "${suites[@]}" "${limitations[@]}"
tail -n 1 "$out/summary.txt"

if [[ "${COVERAGE_NO_GATE:-0}" != 1 ]]; then
  gate=("$PYTHON_BIN" scripts/coverage/gate.py "$out/report.json" --record)
  if [[ "${COVERAGE_REQUIRE_BASELINE:-0}" == 1 ]]; then gate+=(--require); fi
  "${gate[@]}"
fi
printf 'Coverage reports: %s/%s/index.html (HTML), report.md, report.json, coverage.out\n' "$(pwd)" "$out"
