#!/usr/bin/env bash
# Test of scripts/release-notes.sh on a temporary git repository with two tags, a stub harness and a stub `gh`.
# Run: scripts/ci/release-notes_test.sh
set -euo pipefail
script=$(cd "$(dirname "$0")/.." && pwd)/release-notes.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/release-notes.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin" "$tmp/repo"
# The stub harness prints the refs it was given; the stub gh keeps the body in a file.
printf '#!/usr/bin/env bash\necho "diff $3 $5"\n' > "$tmp/bin/harness"
cat > "$tmp/bin/gh" <<'STUB'
#!/usr/bin/env bash
case "$1 $2" in
  "release view") cat "$GH_BODY" ;;
  "release edit") cat > "$GH_BODY" ;;
  *) exit 1 ;;
esac
STUB
chmod +x "$tmp/bin/harness" "$tmp/bin/gh"
export PATH="$tmp/bin:$PATH" HARNESS="$tmp/bin/harness" GH_BODY="$tmp/body"
cd "$tmp/repo"
git init -q
git config user.email t@t; git config user.name t; git config commit.gpgsign false
mkdir release sub; echo "[]" > release/reasons.json; git add release; git commit -q -m one; git tag v1
git commit -q --allow-empty -m two; git tag v2
fail=0
want() { # <what> <got> <want>
  if [ "$2" != "$3" ]; then printf 'FAIL: %s\n got:  %s\n want: %s\n' "$1" "$2" "$3"; fail=1; fi
}
want print "$(cd sub && "$script" v2)" "diff v1 v2"
want reasons "$(git status --porcelain)" ""
printf 'generated notes\n' > "$GH_BODY"
"$script" v2 --publish
first=$(cat "$GH_BODY")
want publish "$first" "$(printf 'generated notes\n\n<!-- truth-diff -->\ndiff v1 v2\n<!-- /truth-diff -->')"
"$script" v2 --publish
want idempotent "$(cat "$GH_BODY")" "$first"
if "$script" v1 2>/dev/null; then echo "FAIL: the first tag has no previous tag"; fail=1; fi
[ "$fail" = 0 ] && echo "release-notes_test: ok"
exit "$fail"
