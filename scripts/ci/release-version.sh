#!/usr/bin/env bash
# The release-PR version check: on the PR of tagpr (head ref `tagpr-from-*`, title `Release for vX.Y.Z`),
# a patch while the truth changed since the latest tag fails, so does a minor while it did not, and so does a new major version. Every other PR passes.
#   scripts/ci/release-version.sh <event.json> <latest-tag>
# HARNESS overrides the command that runs the harness (the test uses it).
set -euo pipefail
[ "$#" = 2 ] || { echo "usage: $0 <event.json> <latest-tag>" >&2; exit 2; }
event=$1
tag=$2
ref=$(jq -r '.pull_request.head.ref // ""' "$event")
case "$ref" in tagpr-from-*) ;; *) echo "not a release PR: skipped"; exit 0 ;; esac
[ -n "$tag" ] || { echo "no v* tag: skipped"; exit 0; }
title=$(jq -r '.pull_request.title // ""' "$event")
re='(^|[[:space:]])Release for v?([0-9]+)\.([0-9]+)\.([0-9]+)[[:space:]]*$'
oldre="^v?([0-9]+)\.([0-9]+)\.([0-9]+)$"
if [[ ! $title =~ $re ]]; then echo "::error::the release PR title does not match 'Release for vX.Y.Z': $title" >&2; exit 1; fi
new=("${BASH_REMATCH[2]}" "${BASH_REMATCH[3]}")
newpatch=${BASH_REMATCH[4]}
if [[ ! $tag =~ $oldre ]]; then echo "::error::the latest tag is not vX.Y.Z: $tag" >&2; exit 1; fi
if [ "${new[0]}" != "${BASH_REMATCH[1]}" ]; then
  echo "::error::$title raises the major version over $tag: the major version is not raised for now (the project stays at v0.x). Remove the major label from the release PR and from the merged PRs." >&2
  exit 1
fi
if [ "${new[1]}" -lt "${BASH_REMATCH[2]}" ] || { [ "${new[1]}" = "${BASH_REMATCH[2]}" ] && [ "${BASH_REMATCH[3]}" -ge "${newpatch}" ]; }; then
  echo "::error::$title is not higher than the latest tag $tag: a release version must be higher." >&2
  exit 1
fi
# shellcheck disable=SC2086
report=$(${HARNESS:-go run ./harness/cmd/harness} truth-diff -old "$tag" -new WORKTREE -format json)
# The label rule: only rows added, removed or changed make the truth change. A `fields` change of a `meta` row (a toolchain bump
# in _meta.json) is a patch. So is a `fields` change of a `perf-meta` row (a perf meta.json) that touches only the toolchain-style
# keys (`toolchain`, `lang_version`); the other keys (`complete`, `types`, `counts`, ...) describe the truth and make it minor.
# The perf-meta keys that a toolchain bump changes alone (docs/SPEC.md §6).
patchkeys='["toolchain", "lang_version"]'
changed=0
[ "$(jq --argjson patchkeys "$patchkeys" '[.changes[] | select((.class == "fields" and (.kind == "meta" or (.kind == "perf-meta" and (([(.old // {}), (.new // {})] | add | keys) - $patchkeys | length) == 0))) | not)] | length' <<<"$report")" = 0 ] || changed=1
if [ "${new[0]}.${new[1]}" = "${BASH_REMATCH[1]}.${BASH_REMATCH[2]}" ]; then kind="patch"; else kind="minor"; fi
if [ "$kind" = patch ] && [ "$changed" = 1 ]; then
  echo "::error::$title is a patch over $tag, but the truth changed: a tag that changes the truth is minor. Add the minor label to a PR of the release." >&2
  exit 1
fi
if [ "$kind" = minor ] && [ "$changed" = 0 ]; then
  echo "::error::$title is a minor over $tag, but the truth did not change: minor is not raised unless the truth changes. Remove the tagpr:minor label from the release PR, or the minor label from the merged PRs, so that it becomes a patch." >&2
  exit 1
fi
echo "release $title is a $kind over $tag and the truth $([ "$changed" = 1 ] && echo changed || echo did not change): ok"
