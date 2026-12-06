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
