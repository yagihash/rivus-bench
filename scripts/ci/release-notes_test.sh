#!/usr/bin/env bash
# Test of scripts/release-notes.sh on a temporary git repository with two tags, a stub harness and a stub `gh`.
# Run: scripts/ci/release-notes_test.sh
set -euo pipefail
script=$(cd "$(dirname "$0")/.." && pwd)/release-notes.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/release-notes.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin" "$tmp/repo"
# The stub harness prints the refs it was given; the stub gh keeps the body in a file.
# With -max-bytes it prints the short block, as the real one trims; with -format json -o it writes the file; otherwise a long report.
cat > "$tmp/bin/harness" <<'STUB'
#!/usr/bin/env bash
args=" $* "
case "$args" in
  *" -o "*) out=${args##* -o }; out=${out%% *}; echo "full $3 $5" > "$out"; exit 0 ;;
  *" -max-bytes "*) m=${args##* -max-bytes }; m=${m%% *}; echo "$m" > "$GH_BUDGET"; echo "diff $3 $5"; echo "| summary table |"; exit 0 ;;
esac
echo "diff $3 $5"; echo "| summary table |"
for i in $(seq 3000); do echo "row $i of a very long report, row row row row row row row row row row"; done
STUB
cat > "$tmp/bin/gh" <<'STUB'
#!/usr/bin/env bash
case "$1 $2" in
  "release view") cat "$GH_BODY" ;;
  "release edit") cat > "$GH_BODY" ;;
  "release upload") echo "$*" >> "$GH_UPLOADS"; exit 1 ;;
  *) exit 1 ;;
esac
STUB
chmod +x "$tmp/bin/harness" "$tmp/bin/gh"
export PATH="$tmp/bin:$PATH" HARNESS="$tmp/bin/harness" GH_BODY="$tmp/body" GH_UPLOADS="$tmp/uploads" GH_BUDGET="$tmp/budget"
cd "$tmp/repo"
git init -q
git config user.email t@t; git config user.name t; git config commit.gpgsign false
mkdir release sub; echo "[]" > release/reasons.json; git add release; git commit -q -m one; git tag v0.1.0
git commit -q --allow-empty -m mid; git tag pre-docs-cleanup
git commit -q --allow-empty -m two; git tag v0.2.0
fail=0
want() { # <what> <got> <want>
  if [ "$2" != "$3" ]; then printf 'FAIL: %s\n got:  %s\n want: %s\n' "$1" "$2" "$3"; fail=1; fi
}
want print "$(cd sub && "$script" v0.2.0 | head -1)" "diff v0.1.0 v0.2.0"
want reasons "$(git status --porcelain)" ""
printf 'generated notes\n' > "$GH_BODY"
"$script" v0.2.0 --publish
first=$(cat "$GH_BODY")
want publish "$first" "$(printf 'generated notes\n\n<!-- truth-diff -->\ndiff v0.1.0 v0.2.0\n| summary table |\n\nEvery row: the release asset `truth-diff-v0.1.0-v0.2.0.md` (`truth-diff-v0.1.0-v0.2.0.json` is the same for a script; checksums in `truth-diff-v0.1.0-v0.2.0_checksums.txt`). A release without assets: run `harness truth-diff -old v0.1.0 -new v0.2.0 -format md`, see [Using a version](https://github.com/yagihash/rivus-bench#using-a-version).\n<!-- /truth-diff -->')"
want no-upload "$(cat "$tmp/uploads" 2>/dev/null)" ""
want per-row-lists-dropped "$(cat "$tmp/budget")" "1"
"$script" v0.2.0 --publish
want idempotent "$(cat "$GH_BODY")" "$first"
# A long report (about 200000 characters) under a large MAXBODY: the stub ignores -max-bytes and -trim-note, and the script publishes it as is.
printf '#!/usr/bin/env bash\necho "| summary table |"\nfor i in $(seq 3000); do echo "row $i of a very long report, row row row row row row row"; done\n' > "$tmp/bin/trim"
chmod +x "$tmp/bin/trim"
printf 'generated notes\n' > "$GH_BODY"
HARNESS="$tmp/bin/trim" MAXBODY=300000 "$script" v0.2.0 --publish
want no-upload-trim "$(cat "$tmp/uploads" 2>/dev/null)" ""
# The real harness trims; the script must also refuse a block that is still too long (a stub that ignores the budget).
printf '#!/usr/bin/env bash\nfor i in $(seq 3000); do echo "row $i of a very long report, row row row row row row row"; done\n' > "$tmp/bin/long"
chmod +x "$tmp/bin/long"
printf 'generated notes\n' > "$GH_BODY"; : > "$tmp/uploads"
if HARNESS="$tmp/bin/long" "$script" v0.2.0 --publish 2>/dev/null; then echo "FAIL: a block over the limit was published"; fail=1; fi
want untouched "$(cat "$GH_BODY")" "generated notes"
want not-uploaded "$(cat "$tmp/uploads" 2>/dev/null)" ""
if "$script" v0.1.0 2>/dev/null; then echo "FAIL: the first tag has no previous tag"; fail=1; fi
[ "$fail" = 0 ] && echo "release-notes_test: ok"
exit "$fail"
