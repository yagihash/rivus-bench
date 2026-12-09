#!/usr/bin/env bash
# Test of scripts/release-assets.sh on a temporary git repository with two tags and a stub harness.
# Run: scripts/ci/release-assets_test.sh
set -euo pipefail
script=$(cd "$(dirname "$0")/.." && pwd)/release-assets.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/release-assets.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin" "$tmp/repo"
# The stub harness writes "<format> <old> <new>" to the -o file.
cat > "$tmp/bin/harness" <<'STUB'
#!/usr/bin/env bash
args=" $* "
fmt=${args##* -format }; fmt=${fmt%% *}
out=${args##* -o }; out=${out%% *}
echo "$fmt $3 $5" > "$out"
STUB
chmod +x "$tmp/bin/harness"
export HARNESS="$tmp/bin/harness"
cd "$tmp/repo"
git init -q
git config user.email t@t; git config user.name t; git config commit.gpgsign false
mkdir release; echo "[]" > release/reasons.json; git add release; git commit -q -m one; git tag v0.1.0
git commit -q --allow-empty -m mid; git tag pre-docs-cleanup
git commit -q --allow-empty -m two; git tag v0.2.0
fail=0
want() { # <what> <got> <want>
  if [ "$2" != "$3" ]; then printf 'FAIL: %s\n got:  %s\n want: %s\n' "$1" "$2" "$3"; fail=1; fi
}
mkdir sub
(cd sub && "$script" v0.2.0 "$tmp/out/dir")
want files "$(cd "$tmp/out/dir" && printf '%s\n' * | LC_ALL=C sort)" "$(printf 'truth-diff-v0.1.0-v0.2.0.json\ntruth-diff-v0.1.0-v0.2.0.md\ntruth-diff-v0.1.0-v0.2.0_checksums.txt')"
want md "$(cat "$tmp/out/dir/truth-diff-v0.1.0-v0.2.0.md")" "md v0.1.0 v0.2.0"
want json "$(cat "$tmp/out/dir/truth-diff-v0.1.0-v0.2.0.json")" "json v0.1.0 v0.2.0"
want checksums "$(awk '{print $2}' "$tmp/out/dir/truth-diff-v0.1.0-v0.2.0_checksums.txt")" "$(printf 'truth-diff-v0.1.0-v0.2.0.md\ntruth-diff-v0.1.0-v0.2.0.json')"
(cd "$tmp/out/dir" && if command -v sha256sum >/dev/null; then sha256sum -c truth-diff-v0.1.0-v0.2.0_checksums.txt >/dev/null; else shasum -a 256 -c truth-diff-v0.1.0-v0.2.0_checksums.txt >/dev/null; fi) || { echo "FAIL: checksums do not verify"; fail=1; }
if "$script" v0.1.0 "$tmp/out/x" 2>/dev/null; then echo "FAIL: the first tag has no previous tag"; fail=1; fi
[ "$fail" = 0 ] && echo "release-assets_test: ok"
exit "$fail"
