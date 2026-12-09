#!/usr/bin/env bash
# The release assets of <tag>: the full truth-diff against the tag before it, written to <outdir>.
#   scripts/release-assets.sh <tag> <outdir>
# Files: truth-diff-<prev>-<tag>.md (the full Markdown), truth-diff-<prev>-<tag>.json (the JSON), and
# truth-diff-<prev>-<tag>_checksums.txt (sha256 of the two). Called by the build job of .github/workflows/tagpr.yml, which uploads them to
# the draft release (the release is immutable once published, so nothing can be added later). HARNESS overrides the command that runs the harness.
set -euo pipefail
[ "$#" = 2 ] || { echo "usage: $0 <tag> <outdir>" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"
tag=$1
out=$2
prev=$(git describe --tags --abbrev=0 --match 'v[0-9]*.[0-9]*.[0-9]*' "$tag^")
mkdir -p "$out"
base="truth-diff-$prev-$tag"
# shellcheck disable=SC2206
h=(${HARNESS:-go run ./harness/cmd/harness})
for f in md json; do
  "${h[@]}" truth-diff -old "$prev" -new "$tag" -format "$f" -reasons release/reasons.json -o "$out/$base.$f"
done
sum() { if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi; }
(cd "$out" && sum "$base.md" "$base.json" > "${base}_checksums.txt")
