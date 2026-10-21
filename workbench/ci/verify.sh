#!/usr/bin/env bash
set -euo pipefail

workbench_directory="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$workbench_directory"

go_command="${GO:-go}"
gofmt_command="${GOFMT:-gofmt}"
export GOWORK=off

# Compare with the starting contents so this also works in a generated package
# before its author has initialized Git or committed the module files.
verification_directory="$(mktemp -d)"
trap 'rm -rf "$verification_directory"' EXIT
for module_file in go.mod go.sum tools/go.mod tools/go.sum; do
  mkdir -p "$verification_directory/$(dirname "$module_file")"
  cp "$module_file" "$verification_directory/$module_file"
done

formatting="$("$gofmt_command" -l .)"
if [[ -n "$formatting" ]]; then
  printf '%s\n' "$formatting"
  printf '%s\n' 'Run make -C workbench format from the package root.' >&2
  exit 1
fi

"$go_command" mod download
"$go_command" -C tools mod download
"$go_command" vet ./...
"$go_command" test -race -count=1 ./...
"$go_command" mod tidy
"$go_command" -C tools mod tidy

module_files_changed=0
for module_file in go.mod go.sum tools/go.mod tools/go.sum; do
  if ! cmp -s "$verification_directory/$module_file" "$module_file"; then
    printf 'Workbench %s changed during verification. Review and commit the tidy result.\n' "$module_file" >&2
    diff -u "$verification_directory/$module_file" "$module_file" || true
    module_files_changed=1
  fi
done
exit "$module_files_changed"
