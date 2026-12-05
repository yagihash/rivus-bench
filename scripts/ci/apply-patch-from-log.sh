#!/usr/bin/env bash
# Reads the log of a failed CI run on stdin (`gh run view <run> --log-failed`), finds the block that `check_clean` of lib.sh printed
# (-----BEGIN PATCH----- ... -----END PATCH-----) and applies it to the working tree. The lines of the log start with
# "<job>\t<step>\t<timestamp> "; that prefix is cut off.
set -euo pipefail
cd "$(dirname "$0")/../.."
tmp=$(mktemp "${TMPDIR:-/tmp}/patch.XXXXXX")
trap 'rm -f "$tmp"' EXIT
awk -F'\t' 'NF >= 3 { sub(/^[^ ]* /, "", $3); print $3 }' | awk '/^-----BEGIN PATCH-----$/{on=1;next} /^-----END PATCH-----$/{on=0} on' | base64 -d | gunzip > "$tmp" || true
if ! [ -s "$tmp" ]; then
  echo "no patch block in the log" >&2
  exit 1
fi
git apply --index "$tmp"
git status --short
