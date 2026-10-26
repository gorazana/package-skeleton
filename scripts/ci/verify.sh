#!/usr/bin/env bash
# Same entry point for the skeleton, generated framework packages and libraries.
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
export GOWORK=off
# Leave Go toolchain selection to the caller and Go's configured policy.
go_command="${GO:-go}"
python_command="${PYTHON:-python3}"
"$go_command" version
"$python_command" scripts/release/guard.py --check-package
"$python_command" -m unittest discover -s scripts/release -p 'test_*.py'
if [[ -f scripts/coverage/test_coverage.py ]]; then "$python_command" -m unittest discover -s scripts/coverage -p 'test_*.py'; fi

formatting="$(find . -path './.git' -prune -o -path './vendor' -prune -o -path './workbench' -prune -o -type f -name '*.go' -exec gofmt -l {} +)"
if [[ -n "$formatting" ]]; then printf '%s\n' "$formatting"; echo 'Unformatted Go source.' >&2; exit 1; fi
"$go_command" mod download
"$go_command" vet ./...
"$go_command" test -race -parallel=2 -timeout=30m -count=1 ./...
if [[ -d tests/e2e ]]; then "$go_command" test -tags=integration -count=1 ./tests/e2e; fi
if [[ -f workbench/ci/verify.sh ]]; then bash workbench/ci/verify.sh; fi
if [[ -f scripts/ci/terminal_smoke.py ]]; then "$python_command" scripts/ci/terminal_smoke.py; fi

# Works even before a generated package has been committed to Git.
backup="$(mktemp -d)"
trap 'rm -rf "$backup"' EXIT
cp go.mod "$backup/go.mod"
if [[ -f go.sum ]]; then cp go.sum "$backup/go.sum"; fi
"$go_command" mod tidy
cmp go.mod "$backup/go.mod"
if [[ -f "$backup/go.sum" ]]; then
  cmp go.sum "$backup/go.sum"
elif [[ -s go.sum ]]; then
  echo 'go mod tidy introduced go.sum; review and commit it.' >&2; exit 1
fi
printf '%s\n' 'Package verification passed.'
