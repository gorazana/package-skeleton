#!/usr/bin/env bash
set -euo pipefail

export GOWORK=off
export GOTOOLCHAIN=local
export CGO_ENABLED="${CGO_ENABLED:-1}"

echo "::group::Toolchain"
go version
git status --short
echo "::endgroup::"

echo "::group::Identity and generated contract audit"
python3 - <<'PY'
import json
from pathlib import Path
module = next(x.removeprefix('module ').strip() for x in Path("go.mod").read_text().splitlines() if x.startswith("module "))
manifest = json.loads(Path("package.gorazana.json").read_text())
expected = manifest["module"]
if expected == "{{MODULE}}":
    expected = "github.com/gorazana/package-skeleton"  # template source identity
if module != expected:
    raise SystemExit(f"Go module {module!r} does not match package declaration {expected!r}")
PY
if git grep -n 'github.com/elcomware/goravel-package-skeleton' -- '*.go' '*.mod' '*.stub' 'template.json'; then
  echo "Former module identity detected" >&2
  exit 1
fi
python3 -m json.tool template.json >/dev/null
python3 -m json.tool package.gorazana.json >/dev/null
echo "::endgroup::"

echo "::group::Go formatting"
bad="$(find . -path './workbench' -prune -o -type f -name '*.go' -exec gofmt -l {} +)"
if [[ -n "$bad" ]]; then
  echo "$bad"; echo "Unformatted Go sources" >&2; exit 1
fi
echo "::endgroup::"

echo "::group::Root package"
go mod download
go vet ./...
go test -race -count=1 ./...
go test -tags=integration -count=1 ./tests/e2e
echo "::endgroup::"

echo "::group::Native consumer workbench"
bash workbench/ci/verify.sh
echo "::endgroup::"

echo "::group::Go module tidiness"
go mod tidy
git diff --exit-code -- go.mod go.sum workbench/go.mod workbench/go.sum workbench/tools/go.mod workbench/tools/go.sum
echo "::endgroup::"

echo "Skeleton checks passed; this does not certify PostgreSQL, browser UI, or private module distribution."
