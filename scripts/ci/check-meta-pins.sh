#!/usr/bin/env bash
# Checks that every committed _meta.json of a language records the toolchain that CI installs, as the repository pins it:
#   go:   the `toolchain` line of go.mod                         (`toolchain go1.27.5`   <-> "go1.27.5")
#   dart: the `sdk:` pins of .github/workflows/ci.yml, each with the renovate dart-version comment  (`sdk: 3.14.1`         <-> "3.14.1 (stable)")
#   rust: the `channel` of rust-toolchain.toml                   (`channel = "1.100.0"` <-> "1.100.0 (0ef1bc386 2026-11-09)")
# A bump of a pin that does not retake the truth (or a truth taken with another toolchain) fails here, not later as a diff of the take.
#   scripts/ci/check-meta-pins.sh <go|dart|rust>
# ROOT overrides the repository root (the test uses it).
set -euo pipefail
[ "$#" = 1 ] || { echo "usage: $0 <go|dart|rust>" >&2; exit 2; }
lang=$1
root=${ROOT:-$(cd "$(dirname "$0")/../.." && pwd)}
case "$lang" in
  go) pin=$(sed -n 's/^toolchain[[:space:]][[:space:]]*\(go[0-9][^[:space:]]*\).*/\1/p' "$root/go.mod") ;;
  dart)
    # every `sdk:` line must carry the renovate comment (one without it is a pin renovate does not bump); `sdk: stable` is not a pin
    if bad=$(grep -En '^[[:space:]]*sdk:[[:space:]]*[0-9]' "$root/.github/workflows/ci.yml" | grep -v '# renovate: datasource=dart-version'); then
      echo "::error::check-meta-pins: an sdk pin without the renovate dart-version comment: $bad" >&2
      exit 1
    fi
    pin=$(sed -n 's/^[[:space:]]*sdk:[[:space:]]*\([0-9][^[:space:]#]*\)[[:space:]]*# renovate: datasource=dart-version.*/\1/p' "$root/.github/workflows/ci.yml" | sort -u)
    ;;
  rust) pin=$(sed -n 's/^channel[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' "$root/rust-toolchain.toml") ;;
  *) echo "unknown language '$lang' (want go, dart or rust)" >&2; exit 2 ;;
esac
if [ -z "$pin" ] || [ "$(printf '%s\n' "$pin" | wc -l | tr -d ' ')" != 1 ]; then
  echo "::error::check-meta-pins: want exactly one $lang pin, found: ${pin:-none}" >&2
  exit 1
fi
fail=0
n=0
for f in "$root"/*/"$lang"/_meta.json; do
  [ -e "$f" ] || continue
  n=$((n + 1))
  tc=$(sed -n 's/.*"toolchain": *"\([^"]*\)".*/\1/p' "$f")
  case "$tc" in
    "$pin" | "$pin "*) ;;
    *) echo "::error::${f#"$root"/}: toolchain \"$tc\" is not the pinned $lang version $pin" >&2; fail=1 ;;
  esac
done
[ "$n" -gt 0 ] || { echo "::error::check-meta-pins: no _meta.json of $lang found" >&2; exit 1; }
[ "$fail" = 0 ] && echo "check-meta-pins: $n _meta.json files of $lang agree with the pin $pin"
exit "$fail"
