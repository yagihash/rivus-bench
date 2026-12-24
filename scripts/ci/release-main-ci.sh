#!/usr/bin/env bash
# The check of the release pull request (the `release-main-ci` job of ci.yml): it does not run the checks of main again, it requires that
# the run of ci.yml for the push of the commit of main it is based on (the merge base of its head and base) succeeded. It waits while that
# run has not completed. It passes on the conclusion `success` only: any other conclusion, no run after a few minutes, more than 5 failed
# API calls in a row and the time limit all fail. It reads the newest attempt, so after main's failed run is run again and passes, running this job again is enough.
#   scripts/ci/release-main-ci.sh <owner/repo> <base-sha> <head-sha>
# gh reads GH_TOKEN. POLL_SECONDS, MAX_POLLS and MISSING_POLLS override the timing (the test uses them);
# a failed call is tried again after POLL_SECONDS.
set -euo pipefail
[ "$#" = 3 ] || { echo "usage: $0 <owner/repo> <base-sha> <head-sha>" >&2; exit 2; }
repo=$1 base=$2 head=$3
poll=${POLL_SECONDS:-30}
max=${MAX_POLLS:-90}         # 45 minutes: main's jobs may wait for a runner
missing=${MISSING_POLLS:-10} # 5 minutes for the run to appear
retries=5                    # failed API calls in a row that are tried again

fail() { echo "::error::$1" >&2; exit 1; }
is_sha() { [[ $1 =~ ^[0-9a-f]{40}$ ]]; }
{ is_sha "$base" && is_sha "$head"; } || fail "the base and head are not commit ids"

for ((errors = 1; ; errors++)); do
  sha=$(gh api "repos/$repo/compare/$base...$head" --jq '.merge_base_commit.sha') && break
  [ "$errors" -le "$retries" ] || fail "the API did not give the merge base"
  sleep "$poll"
done
is_sha "$sha" || fail "the API gave no merge base"
echo "the release pull request is based on $sha"

errors=0 # failed calls in a row
for ((i = 1; ; i++)); do
  # The newest run of ci.yml for the push of that commit to main, as "<status> <conclusion> <url>"; nothing when there is none.
  if ! run=$(gh api "repos/$repo/actions/workflows/ci.yml/runs?head_sha=$sha&event=push&branch=main" \
    --jq '.workflow_runs | sort_by(.run_number) | last // empty | "\(.status) \(.conclusion) \(.html_url)"'); then
    errors=$((errors + 1))
    [ "$errors" -le "$retries" ] || fail "the API did not give the runs of main"
    echo "the API did not give the runs of main ($errors in a row), trying again"
  else
    errors=0
    if [ -z "$run" ]; then
      [ "$i" -lt "$missing" ] || fail "no CI run of main for $sha"
      echo "no CI run of main for $sha yet"
    else
      read -r status conclusion url <<<"$run"
      echo "CI of main: $status $conclusion $url"
      if [ "$status" = completed ]; then
        [ "$conclusion" = success ] ||
          fail "CI of main for $sha ended with $conclusion. Run it again and, when it passes, run this job again: $url"
        exit 0
      fi
    fi
  fi
  [ "$i" -lt "$max" ] || fail "CI of main for $sha did not complete in time"
  sleep "$poll"
done
