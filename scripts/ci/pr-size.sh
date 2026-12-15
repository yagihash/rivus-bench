#!/usr/bin/env bash
# Warns (never fails) when a pull request's code diff is over LIMIT lines (default 250; .claude/rules/pr-size.md asks for about 200).
# The code diff leaves out tests, generated fixtures and truth, and docs: tests (*_test.*), the generated trees (fixtures/, truth/,
# combos/, axes/, codegen/, stdlib/, programs/, perf/), docs/ and *.md. Templates, meaning tables, scripts and workflows count.
#   scripts/ci/pr-size.sh [<base> [<head>]]     (default: HEAD^1 HEAD, the merge commit of a pull request's checkout)
set -euo pipefail
base=${1:-HEAD^1}
head=${2:-HEAD}
limit=${LIMIT:-250}
total=$(git diff --numstat "$base" "$head" -- . \
  ':(exclude,glob)**/*_test.*' ':(exclude,glob)**/testdata/**' \
  ':(exclude)fixtures' ':(exclude)truth' ':(exclude)combos' ':(exclude)axes' ':(exclude)codegen' ':(exclude)stdlib' ':(exclude)programs' ':(exclude)perf' \
  ':(exclude)docs' ':(exclude,glob)**/*.md' |
  awk '$1 != "-" { n += $1 + $2 } END { print n + 0 }')
echo "code diff (without tests, fixtures, truth, docs): $total lines (warns above $limit)"
if [ "$total" -gt "$limit" ]; then
  echo "::warning::this pull request's code diff is $total lines (without tests, fixtures, truth and docs); keep it around 200 and split larger work (.claude/rules/pr-size.md)"
fi
