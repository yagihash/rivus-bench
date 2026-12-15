#!/usr/bin/env bash
# `rust_take_mode`: which take of the Rust truth a run does (docs/SPEC.md §6). Sourced by rust.sh; tested by
# rust-mode_test.sh. It reads GITHUB_EVENT_NAME:
#   pull_request -> "pr":   verify the input index, then take only the fixtures whose input hash changed (-skip-unchanged)
#   anything else (push to main, workflow_dispatch, schedule, a local run: unset) -> "full": take every fixture, the determinism check
rust_take_mode() {
  case "${GITHUB_EVENT_NAME:-}" in
    pull_request) echo pr ;;
    *) echo full ;;
  esac
}

# `rust_shared_changed <base index file> <head index file>`: succeeds when the `shared` hash of the index (docs/SPEC.md §6) differs from the
# one of the pull request's base, so that the harness, the runtime or the toolchain changed and the truth of the `arch` rows, which no
# machine but linux/amd64 can take, has to be taken again here. A base file that is missing or has no `shared` (schema 1) counts as changed.
_rust_shared() { sed -n 's/.*"shared": *"\([0-9a-f]*\)".*/\1/p' "$1" 2>/dev/null | head -n 1; }
rust_shared_changed() {
  local base head
  base=$(_rust_shared "$1")
  head=$(_rust_shared "$2")
  [ -z "$base" ] || [ "$base" != "$head" ]
}

# `rust_hand_edited <base ref> <head ref>` reads the paths of the files the pull request changed under truth/rust (one per line) on stdin and
# prints the id of each fixture whose truth changed while its hash file (truth/rust/<id>.inputs) did not. The truth of a fixture is a function
# of its inputs, so that is a hand edit (or a stale commit): the fixture has to be taken again. Only for a run where the `shared` hash did not
# change: when it did, every truth may change with the same fixture hashes. A ref is a git revision (HEAD^1, HEAD, or a worktree: `-` reads
# the file from the working tree). Files that start with `_` and the hash files themselves are not fixtures' truth.
_rust_hash() { # <ref> <id>
  if [ "$1" = - ]; then cat "truth/rust/$2.inputs" 2>/dev/null || echo none
  else git show "$1:truth/rust/$2.inputs" 2>/dev/null || echo none; fi
}
rust_hand_edited() {
  local f id b h
  while IFS= read -r f; do
    f=${f##*/}
    case "$f" in _*|*.inputs) continue ;; esac
    id=${f%.*.jsonl}
    b=$(_rust_hash "$1" "$id")
    h=$(_rust_hash "$2" "$id")
    [ "$b" = none ] && [ "$h" = none ] && continue # in neither: nothing to compare
    if [ "$b" = "$h" ]; then echo "$id"; fi
  done | sort -u
}

# `rust_arch_take_flags <shared changed: 1|0>` prints the flags that the take of the `arch` rows gets besides `-arch-only` (rust.sh, pr mode). When
# the `shared` hash changed, every `arch` row is taken again (no flag). Otherwise `-skip-unchanged`: only the `arch` rows whose own hash moved
# are taken (a change of the resolver or of the flow files moves it), and nothing is built when none did.
rust_arch_take_flags() {
  if [ "$1" = 1 ]; then echo; else echo -skip-unchanged; fi
}

# `rust_inputs_removed` reads the paths that the take of the `arch` rows deleted under truth/rust (one per line) on stdin and succeeds when one of
# them is a `<id>.inputs` file. That happens when the committed `shared` hash is stale: the take rewrites `shared` and removes the hash files
# of the fixtures it did not take (harness/truth/inputs.go), so `-verify-inputs` then reports each of them as having no hash file, and only a
# full take (no -arch-only) brings them back.
rust_inputs_removed() {
  grep -q '\.inputs$'
}
