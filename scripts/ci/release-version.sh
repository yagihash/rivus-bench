#!/usr/bin/env bash
# The release-PR version check (docs/G12-PLAN.md §4, option B): on the PR of tagpr (head ref `tagpr-from-*`, title `Release for vX.Y.Z`),
# a patch version while the truth changed since the latest tag fails, and so does a new major version. Every other PR passes.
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
if [[ ! $tag =~ $oldre ]]; then echo "::error::the latest tag is not vX.Y.Z: $tag" >&2; exit 1; fi
if [ "${new[0]}" != "${BASH_REMATCH[1]}" ]; then
  echo "::error::$title raises the major version over $tag: the major version is not raised for now (the project stays at v0.x)." >&2
  exit 1
fi
if [ "${new[0]}.${new[1]}" != "${BASH_REMATCH[1]}.${BASH_REMATCH[2]}" ]; then
  echo "release $title is a minor over $tag: ok"
  exit 0
fi
# shellcheck disable=SC2086
report=$(${HARNESS:-go run ./harness/cmd/harness} truth-diff -old "$tag" -new WORKTREE -format json)
if [ "$(jq '.changes | length' <<<"$report")" = 0 ]; then
  echo "release $title is a patch over $tag and the truth did not change: ok"
  exit 0
fi
echo "::error::$title is a patch over $tag, but the truth changed: a tag that changes the truth is minor (docs/G12-PLAN.md §4). Add the minor label to a PR of the release." >&2
exit 1
