#!/usr/bin/env bash
# Test of scripts/ci/release-version.sh with literal event files and a stub harness.
set -euo pipefail
script=$(cd "$(dirname "$0")" && pwd)/release-version.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/release-version.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
printf '#!/usr/bin/env bash\ncat "$STUB_REPORT"\n' > "$tmp/harness"
chmod +x "$tmp/harness"
export HARNESS="$tmp/harness" STUB_REPORT="$tmp/report"
event() { printf '{"pull_request":{"head":{"ref":"%s"},"title":"%s"}}' "$1" "$2" > "$tmp/event"; }
changed='{"changes":[{"kind":"flow","class":"added"}]}'
metaonly='{"changes":[{"kind":"meta","class":"fields"},{"kind":"perf-meta","class":"fields","old":{"toolchain":"go1.27.4"},"new":{"toolchain":"go1.27.5"}},{"kind":"perf-meta","class":"fields","old":{"lang_version":"go1.26"},"new":{"lang_version":"go1.27"}}]}'
perftruth='{"changes":[{"kind":"perf-meta","class":"fields","old":{"toolchain":"go1.27.4","complete":false},"new":{"toolchain":"go1.27.5","complete":true}}]}'
perfnew='{"changes":[{"kind":"perf-meta","class":"fields","new":{"toolchain":"go1.27.5"}},{"kind":"perf-meta","class":"fields","new":{"counts":{"rows":50}}}]}'
perfnewok='{"changes":[{"kind":"perf-meta","class":"fields","new":{"toolchain":"go1.27.5"}}]}'
perfrows='{"changes":[{"kind":"perf-meta","class":"fields","old":{"counts":{"rows":48}},"new":{"counts":{"rows":50}}}]}'
metarow='{"changes":[{"kind":"meta","class":"fields"},{"kind":"calls","class":"added"}]}'
same='{"changes":[]}'
fail=0
want() { # <what> <report> <ref> <title> <expected status>
  printf '%s' "$2" > "$tmp/report"
  event "$3" "$4"
  local got=0
  "$script" "$tmp/event" v0.5.0 >/dev/null 2>&1 || got=$?
  if [ "$got" != "$5" ]; then echo "FAIL: $1: status $got, want $5"; fail=1; fi
}
want "patch with changes fails" "$changed" tagpr-from-v0.5.0 "Release for v0.5.1" 1
want "minor with changes passes" "$changed" tagpr-from-v0.5.0 "Release for v0.6.0" 0
want "minor with no changes fails" "$same" tagpr-from-v0.5.0 "Release for v0.6.0" 1
want "a patch skipping a number with changes fails" "$changed" tagpr-from-v0.5.0 "Release for v0.5.2" 1
want "major fails" "$same" tagpr-from-v0.5.0 "Release for v1.0.0" 1
want "major with changes fails" "$changed" tagpr-from-v0.5.0 "Release for v1.0.0" 1
want "patch with no changes passes" "$same" tagpr-from-v0.5.0 "Release for v0.5.1" 0
want "a lower minor fails" "$same" tagpr-from-v0.5.0 "Release for v0.4.0" 1
want "the same version fails" "$same" tagpr-from-v0.5.0 "Release for v0.5.0" 1
want "other PR passes" "$changed" cage/x/1 "Release for v0.5.1" 0
want "unreadable title fails" "$same" tagpr-from-v0.5.0 "Release soon" 1
want "stray version before the real one uses the real one" "$changed" tagpr-from-v0.5.0 "Release for v0.5.1 (was 0.6.0) Release for v0.6.0" 0
want "stray version before a patch fails" "$changed" tagpr-from-v0.5.0 "Bump 0.6.0: Release for v0.5.1" 1
want "version not at the end fails" "$same" tagpr-from-v0.5.0 "Release for v0.5.1 extra" 1
want "no Release for prefix fails" "$same" tagpr-from-v0.5.0 "v0.5.1" 1
want "patch with only meta fields changes passes" "$metaonly" tagpr-from-v0.5.0 "Release for v0.5.1" 0
want "minor with only meta fields changes fails" "$metaonly" tagpr-from-v0.5.0 "Release for v0.6.0" 1
want "patch with a row change beside meta fails" "$metarow" tagpr-from-v0.5.0 "Release for v0.5.1" 1
want "minor with a row change beside meta passes" "$metarow" tagpr-from-v0.5.0 "Release for v0.6.0" 0
want "patch with a truth-describing perf-meta key fails" "$perftruth" tagpr-from-v0.5.0 "Release for v0.5.1" 1
want "minor with a truth-describing perf-meta key passes" "$perftruth" tagpr-from-v0.5.0 "Release for v0.6.0" 0
want "patch with a perf-meta counts change fails" "$perfrows" tagpr-from-v0.5.0 "Release for v0.5.1" 1
want "patch with a perf-meta change with no old, only a toolchain key, passes" "$perfnewok" tagpr-from-v0.5.0 "Release for v0.5.1" 0
want "patch with a perf-meta change with no old, a counts key, fails" "$perfnew" tagpr-from-v0.5.0 "Release for v0.5.1" 1
[ "$fail" = 0 ] && echo "release-version_test: ok"
exit "$fail"
