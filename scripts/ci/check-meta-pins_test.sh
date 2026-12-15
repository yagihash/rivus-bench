#!/usr/bin/env bash
# Test of scripts/ci/check-meta-pins.sh on a temporary tree. Run: scripts/ci/check-meta-pins_test.sh
set -euo pipefail
script=$(cd "$(dirname "$0")" && pwd)/check-meta-pins.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/meta-pins.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/.github/workflows" "$tmp/truth/go" "$tmp/combos/go" "$tmp/truth/dart" "$tmp/truth/rust"
printf 'module m\n\ngo 1.27\n\ntoolchain go1.27.5\n' > "$tmp/go.mod"
printf '      - uses: x\n        with:\n          sdk: 3.14.1 # renovate: datasource=dart-version depName=dart\n      - with:\n          sdk: 3.14.1 # renovate: datasource=dart-version depName=dart\n      - with:\n          sdk: stable\n' > "$tmp/.github/workflows/ci.yml"
printf '[toolchain]\nchannel = "1.100.0"\n' > "$tmp/rust-toolchain.toml"
meta() { printf '{"lang":"x","toolchain":"%s"}\n' "$2" > "$tmp/$1/_meta.json"; }
meta truth/go go1.27.5
meta combos/go go1.27.5
meta truth/dart "3.14.1 (stable)"
meta truth/rust "1.100.0 (0ef1bc386 2026-11-09)"
fail=0
want() { # <what> <lang> <status>
  local got=0
  ROOT="$tmp" "$script" "$2" >/dev/null 2>&1 || got=$?
  if [ "$got" != "$3" ]; then echo "FAIL: $1: status $got, want $3"; fail=1; fi
}
want "go agrees" go 0
want "dart agrees" dart 0
want "rust agrees" rust 0
meta combos/go go1.27.4
want "one go meta is stale" go 1
meta combos/go go1.27.5
meta truth/dart "3.14.10 (stable)"
want "a longer version that starts with the pin fails" dart 1
meta truth/dart "3.14.1 (stable)"
printf '          sdk: 3.14.2 # renovate: datasource=dart-version depName=dart\n' >> "$tmp/.github/workflows/ci.yml"
want "two sdk pins fail" dart 1
# Back to the good file, then add a pin that agrees with the metas but has no renovate comment: only the new check can fail it.
sed '$d' "$tmp/.github/workflows/ci.yml" > "$tmp/ci.good"
cp "$tmp/ci.good" "$tmp/.github/workflows/ci.yml"
want "one sdk pin again agrees" dart 0
printf '          sdk: 3.14.1\n' >> "$tmp/.github/workflows/ci.yml"
want "an sdk pin without the renovate comment fails" dart 1
cp "$tmp/ci.good" "$tmp/.github/workflows/ci.yml"
rm "$tmp/truth/rust/_meta.json"
want "no _meta.json fails" rust 1
want "unknown language fails" perl 2
[ "$fail" = 0 ] && echo "check-meta-pins_test: ok"
exit "$fail"
