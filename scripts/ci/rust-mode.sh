#!/usr/bin/env bash
# `rust_take_mode`: which take of the Rust truth a run does (docs/DESIGN.md §6, goals.md §3 condition 7.3). Sourced by rust.sh; tested by
# rust-mode_test.sh. It reads GITHUB_EVENT_NAME:
#   pull_request -> "pr":   verify the input index, then take only the fixtures whose input hash changed (-skip-unchanged)
#   anything else (push to main, workflow_dispatch, schedule, a local run: unset) -> "full": take every fixture, the determinism check
rust_take_mode() {
  case "${GITHUB_EVENT_NAME:-}" in
    pull_request) echo pr ;;
    *) echo full ;;
  esac
}

# `rust_shared_changed <base index file> <head index file>`: succeeds when the `shared` hash of the index (docs/DESIGN.md §6) differs from the
# one of the pull request's base, so that the harness, the runtime or the toolchain changed and the truth of the `arch` rows, which no
# machine but linux/amd64 can take, has to be taken again here. A base file that is missing or has no `shared` (schema 1) counts as changed.
_rust_shared() { sed -n 's/^ *"shared": *"\([0-9a-f]*\)".*/\1/p' "$1" 2>/dev/null | head -n 1; }
rust_shared_changed() {
  local base head
  base=$(_rust_shared "$1")
  head=$(_rust_shared "$2")
  [ -z "$base" ] || [ "$base" != "$head" ]
}

# `rust_hand_edited <base index file> <head index file>` reads the paths of the truth files the pull request changed (truth/rust/<id>.<kind>.jsonl,
# one per line) on stdin and prints the id of each fixture whose truth changed while its input hash in the index did not. The truth of a fixture
# is a function of its inputs, so that is a hand edit (or a stale commit): the fixture has to be taken again. Only for a run where the `shared`
# hash did not change: when it did, every truth may change with the same fixture hashes. `_inputs.json` and `_meta.json` are not fixtures.
rust_hand_edited() {
  local f id b h
  while IFS= read -r f; do
    f=${f##*/}
    case "$f" in _*) continue ;; esac
    id=${f%.*.jsonl}
    b=$(jq -r --arg i "$id" '.fixtures[$i] // "none"' "$1" 2>/dev/null || echo none)
    h=$(jq -r --arg i "$id" '.fixtures[$i] // "none"' "$2" 2>/dev/null || echo none)
    if [ "$b" = "$h" ]; then echo "$id"; fi
  done | sort -u
}
