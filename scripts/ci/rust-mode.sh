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
