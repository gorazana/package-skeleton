#!/usr/bin/env bash
# Print a GitHub Actions job summary for the coverage step outcome. A failed
# or missing measurement is stated plainly; this script never changes the
# job result, which the coverage step itself determines.
set -uo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
outcome="${1:-unknown}"
case "$outcome" in
  success) echo '## Coverage: PASSED' ;;
  failure) echo '## Coverage: FAILED — tests, the Go cross-check or the regression gate failed; see the step log.' ;;
  cancelled) echo '## Coverage: CANCELLED — no result.' ;;
  skipped) echo '## Coverage: SKIPPED — not run, so this is not evidence of passing.' ;;
  *) echo "## Coverage: $outcome" ;;
esac
echo
for report in coverage/report.md coverage/workbench.md; do
  if [[ -f "$report" ]]; then
    cat "$report"
    printf '\n---\n\n'
  fi
done
if [[ ! -f coverage/report.md ]]; then
  echo 'Root-module report: NOT PRODUCED.'
fi
if [[ -f workbench/go.mod && ! -f coverage/workbench.md ]]; then
  echo 'Workbench report: NOT PRODUCED.'
fi
echo 'The complete HTML, Markdown, JSON and profile evidence is attached as a workflow artifact.'
