#!/usr/bin/env bash
# Test of scripts/ci/release-main-ci.sh with a stub gh that answers from recorded API responses (no network).
set -euo pipefail
script=$(cd "$(dirname "$0")" && pwd)/release-main-ci.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/release-main-ci.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
base=1111111111111111111111111111111111111111
head=2222222222222222222222222222222222222222
main=3333333333333333333333333333333333333333

# The stub: `gh api <path> --jq <filter>`. The compare call answers from $tmp/compare.json; the Nth runs call from $tmp/runs.N.json
# (the last one again after that). A file holding "ERROR" is a failed call. While $tmp/compare_errors is above 0, a compare call fails.
mkdir "$tmp/bin"
cat > "$tmp/bin/gh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
case "$2" in
  "repos/o/r/compare/$BASE...$HEAD")
    f=$STUB/compare.json
    n=$(cat "$STUB/compare_errors")
    if [ "$n" -gt 0 ]; then echo $((n - 1)) > "$STUB/compare_errors"; echo "gh: HTTP 502" >&2; exit 1; fi ;;
  "repos/o/r/actions/workflows/ci.yml/runs?head_sha=$MAIN&event=push&branch=main")
    n=$(($(cat "$STUB/calls") + 1))
    echo "$n" > "$STUB/calls"
    while [ ! -e "$STUB/runs.$n.json" ]; do n=$((n - 1)); done
    f=$STUB/runs.$n.json ;;
  *) echo "unexpected call: $*" >&2; exit 2 ;;
esac
if [ "$(cat "$f")" = ERROR ]; then echo "gh: HTTP 502" >&2; exit 1; fi
jq -r "$4" "$f"
STUB
chmod +x "$tmp/bin/gh"

run() { # <status> <conclusion> [<run number>] -> one run as the API gives it
  printf '{"status":"%s","conclusion":%s,"run_number":%s,"html_url":"https://example.invalid/run"}' "$1" "$2" "${3:-7}"
}
runs() { local IFS=,; printf '{"total_count":%s,"workflow_runs":[%s]}' "$#" "$*"; }
compare="{\"merge_base_commit\":{\"sha\":\"$main\"}}"
ok=$(runs "$(run completed '"success"')")
none=$(runs)
going=$(runs "$(run in_progress null)")

fail=0
want() { # <what> <expected status> <expected runs calls> <compare answer> <runs answers...>
  local what=$1 status=$2 calls=$3 i=0 got=0 a
  rm -f "$tmp"/*.json
  echo 0 > "$tmp/calls"
  echo "${COMPARE_ERRORS:-0}" > "$tmp/compare_errors"
  printf '%s' "$4" > "$tmp/compare.json"
  shift 4
  for a in "$@"; do i=$((i + 1)); printf '%s' "$a" > "$tmp/runs.$i.json"; done
  STUB="$tmp" BASE=$base HEAD=$head MAIN=$main PATH="$tmp/bin:$PATH" POLL_SECONDS=0 MAX_POLLS=12 MISSING_POLLS=3 \
    "$script" o/r "$base" "$head" > "$tmp/out" 2>&1 || got=$?
  if [ "$got" != "$status" ] || [ "$(cat "$tmp/calls")" != "$calls" ]; then
    echo "FAIL: $what: status $got after $(cat "$tmp/calls") calls, want $status after $calls"
    cat "$tmp/out"
    fail=1
  fi
}

want "success passes" 0 1 "$compare" "$ok"
want "failure fails" 1 1 "$compare" "$(runs "$(run completed '"failure"')")"
want "cancelled fails" 1 1 "$compare" "$(runs "$(run completed '"cancelled"')")"
want "skipped fails" 1 1 "$compare" "$(runs "$(run completed '"skipped"')")"
want "queued and running, then success passes" 0 3 "$compare" "$(runs "$(run queued null)")" "$going" "$ok"
want "running, then failure fails" 1 2 "$compare" "$going" "$(runs "$(run completed '"failure"')")"
want "a run that appears late passes" 0 3 "$compare" "$none" "$none" "$ok"
want "no run found fails" 1 3 "$compare" "$none"
want "still running at the time limit fails" 1 12 "$compare" "$going"
want "the newest run counts" 1 1 "$compare" "$(runs "$(run completed '"failure"' 9)" "$(run completed '"success"' 8)")"
e5=(ERROR ERROR ERROR ERROR ERROR)
want "an error on the runs, then success passes" 0 2 "$compare" ERROR "$ok"
want "5 errors in a row, then success passes" 0 6 "$compare" "${e5[@]}" "$ok"
want "a good call starts the count again" 0 12 "$compare" "${e5[@]}" "$going" "${e5[@]}" "$ok"
want "errors to the end fail" 1 6 "$compare" ERROR
want "errors while waiting to the end fail" 1 7 "$compare" "$going" ERROR
want "errors at the time limit fail" 1 12 "$compare" "$going" "$going" "$going" "$going" "$going" "$going" "$going" "$going" "$going" ERROR
COMPARE_ERRORS=5 want "5 errors on the merge base, then success passes" 0 1 "$compare" "$ok"
COMPARE_ERRORS=6 want "6 errors on the merge base fail" 1 0 "$compare" "$ok"
want "no merge base fails" 1 0 '{}' "$ok"
[ "$fail" = 0 ] && echo "release-main-ci_test: ok"
exit "$fail"
