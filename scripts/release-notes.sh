#!/usr/bin/env bash
# The truth-diff of a tag against the tag before it, as Markdown.
#   scripts/release-notes.sh <tag>             print it (trimmed to fit a release body)
#   scripts/release-notes.sh <tag> --publish   put it in the release body of <tag>, between <!-- truth-diff --> markers
# A rerun replaces the block, so the body does not grow. HARNESS overrides the command that runs the harness (the test uses it).
set -euo pipefail
[ "$#" -ge 1 ] && [ "$#" -le 2 ] && { [ "$#" = 1 ] || [ "$2" = --publish ]; } || { echo "usage: $0 <tag> [--publish]" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"
tag=$1
begin='<!-- truth-diff -->'
end='<!-- /truth-diff -->'
prev=$(git describe --tags --abbrev=0 --match 'v[0-9]*.[0-9]*.[0-9]*' "$tag^")
# The body has the summary only: the header, the summary table and each group's heading and per-language counts. The per-row lists are
# in the release assets (scripts/release-assets.sh, uploaded by tagpr.yml while the release is a draft; the release is immutable once
# published, so no asset can be added later). -max-bytes 1 makes the harness drop every per-row list. A release made before the assets
# existed has none: its groups say to run the harness. The body must still fit what GitHub accepts (125000 characters; MAXBODY less
# the tagpr text), which is a guard: a summary that long fails.
# The body edit is the only write, and it comes last, after the block is known to fit.
maxbody=${MAXBODY:-120000}
publish=false; [ "${2:-}" = --publish ] && publish=true
kept=
if $publish; then
  body=$(gh release view "$tag" --json body --jq .body)
  # Drop an earlier block (the markers and what is between them); the tagpr text stays.
  kept=$(printf '%s\n' "$body" | awk -v b="$begin" -v e="$end" '$0 == b { skip = 1 } !skip { print } $0 == e { skip = 0 }')
fi
[ $((maxbody - ${#kept} - 200)) -gt 0 ] || { echo "release-notes: the release body is already over $maxbody characters" >&2; exit 1; }
base="truth-diff-$prev-$tag"
# The long text about where the full report is goes once, in the closing line; each trimmed group gets the short note.
where='the closing "Every row" line'
# shellcheck disable=SC2206
h=(${HARNESS:-go run ./harness/cmd/harness})
td=("${h[@]}" truth-diff -old "$prev" -new "$tag")
report=$("${td[@]}" -format md -reasons release/reasons.json -max-bytes 1 -trim-note "$where")
report="$report

Every row: the release asset \`$base.md\` (\`$base.json\` is the same for a script; checksums in \`${base}_checksums.txt\`). A release without assets: run \`harness truth-diff -old $prev -new $tag -format md\`, see [Using a version](https://github.com/yagihash/rivus-bench#using-a-version)."
if ! $publish; then
  printf '%s\n' "$report"
  exit 0
fi
if [ $((${#kept} + ${#report} + 100)) -gt "$maxbody" ]; then
  echo "release-notes: the block is still over the limit after trimming (${#report} characters)" >&2
  exit 1
fi
printf '%s\n\n%s\n%s\n%s\n' "$kept" "$begin" "$report" "$end" | gh release edit "$tag" --notes-file -
