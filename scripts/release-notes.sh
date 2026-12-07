#!/usr/bin/env bash
# The truth-diff of a tag against the tag before it, as Markdown (docs/G12-PLAN.md §5.1).
#   scripts/release-notes.sh <tag>             print it
#   scripts/release-notes.sh <tag> --publish   put it in the release body of <tag>, between <!-- truth-diff --> markers
# A rerun replaces the block, so the body does not grow. HARNESS overrides the command that runs the harness (the test uses it).
set -euo pipefail
[ "$#" -ge 1 ] && [ "$#" -le 2 ] && { [ "$#" = 1 ] || [ "$2" = --publish ]; } || { echo "usage: $0 <tag> [--publish]" >&2; exit 2; }
tag=$1
begin='<!-- truth-diff -->'
end='<!-- /truth-diff -->'
prev=$(git describe --tags --abbrev=0 "$tag^")
[ -f release/reasons.json ] || { mkdir -p release; echo '[]' > release/reasons.json; }
# shellcheck disable=SC2086
report=$(${HARNESS:-go run ./harness/cmd/harness} truth-diff -old "$prev" -new "$tag" -format md -reasons release/reasons.json)
if [ "${2:-}" != --publish ]; then
  printf '%s\n' "$report"
  exit 0
fi
body=$(gh release view "$tag" --json body --jq .body)
# Drop an earlier block (the markers and what is between them), then append the new one.
kept=$(printf '%s\n' "$body" | awk -v b="$begin" -v e="$end" '$0 == b { skip = 1 } !skip { print } $0 == e { skip = 0 }')
printf '%s\n\n%s\n%s\n%s\n' "$kept" "$begin" "$report" "$end" | gh release edit "$tag" --notes-file -
