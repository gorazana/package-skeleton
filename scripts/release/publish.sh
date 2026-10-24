#!/usr/bin/env bash
# Called only after the exact source passed the read-only verification job.
# Creating a new reference is atomic: an existing/racing tag aborts publication.
set -euo pipefail
: "${RELEASE_SHA:?verified commit required}"
: "${RELEASE_VERSION:?verified version required}"
: "${GITHUB_REPOSITORY:?repository required}"
: "${PRERELEASE:?verified prerelease flag required}"
[[ "$RELEASE_SHA" =~ ^[0-9a-f]{40}$ ]]
[[ "$RELEASE_VERSION" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$ ]]
[[ "$GITHUB_REPOSITORY" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]
[[ "$PRERELEASE" == true || "$PRERELEASE" == false ]]
[[ "$(git rev-parse HEAD)" == "$RELEASE_SHA" ]]
# Do not update/delete existing tags, including after a partial release failure.
gh api --method POST "repos/$GITHUB_REPOSITORY/git/refs" \
  -f "ref=refs/tags/$RELEASE_VERSION" -f "sha=$RELEASE_SHA" > /dev/null
args=(release create "$RELEASE_VERSION" --repo "$GITHUB_REPOSITORY" --verify-tag --title "$RELEASE_VERSION" --generate-notes)
if [[ "$PRERELEASE" == true ]]; then args+=(--prerelease); fi
gh "${args[@]}"
