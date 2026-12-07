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
mkdir release; echo "[]" > release/reasons.json; git add release; git commit -q -m one; git tag v1
git commit -q --allow-empty -m two; git tag v2
fail=0
want() { # <what> <got> <want>
  if [ "$2" != "$3" ]; then printf 'FAIL: %s\n got:  %s\n want: %s\n' "$1" "$2" "$3"; fail=1; fi
}
mkdir sub
(cd sub && "$script" v2 "$tmp/out/dir")
want files "$(cd "$tmp/out/dir" && printf '%s\n' * | LC_ALL=C sort)" "$(printf 'truth-diff-v1-v2.json\ntruth-diff-v1-v2.md\ntruth-diff-v1-v2_checksums.txt')"
want md "$(cat "$tmp/out/dir/truth-diff-v1-v2.md")" "md v1 v2"
want json "$(cat "$tmp/out/dir/truth-diff-v1-v2.json")" "json v1 v2"
want checksums "$(awk '{print $2}' "$tmp/out/dir/truth-diff-v1-v2_checksums.txt")" "$(printf 'truth-diff-v1-v2.md\ntruth-diff-v1-v2.json')"
(cd "$tmp/out/dir" && if command -v sha256sum >/dev/null; then sha256sum -c truth-diff-v1-v2_checksums.txt >/dev/null; else shasum -a 256 -c truth-diff-v1-v2_checksums.txt >/dev/null; fi) || { echo "FAIL: checksums do not verify"; fail=1; }
if "$script" v1 "$tmp/out/x" 2>/dev/null; then echo "FAIL: the first tag has no previous tag"; fail=1; fi
[ "$fail" = 0 ] && echo "release-assets_test: ok"
exit "$fail"
