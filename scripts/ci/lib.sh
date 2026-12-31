# How CI takes the truth and compares it.
#
# Where the commands live. .github/workflows/ci.yml keeps only the triggers, permissions, concurrency, the jobs and runners, and the action
# steps (checkout, toolchain setup, caches, the sensor, `ci-ok`), plus one step per check that runs a script: scripts/ci/go.sh, dart.sh and
# rust.sh (this file is the shared helper). A job holds several checks of one language. Everything they check (the steps below, their order and flags) is in those scripts, and each
# part prints `::group::<step name>` so a failure shows which check failed. Changing what CI checks is therefore a change to scripts/ci/;
# only triggers, permissions, toolchains and actions need .github/workflows/ (which needs the user's approval). A script must not need a
# secret or token the job does not give it: nothing that uses one moves into a script.
#
# The three steps that take the truth of the base set (`truth-go`, `dart` and `rust`; the `go` step only vets and runs the tests; ubuntu-latest)
# each do, in this order. The other steps (combos, programs, the short checks `small-<lang>`, ...) use the `*_mode` functions below:
#  1. `harness check-grammar` (with --no-todo, on in CI): run the lister, diff kinds.txt, check that the table covers it, and that no `todo`
#     remains (neither a `todo` row nor a `no: todo` flow column); also that every row of the committed truth/<lang>/*.flow.jsonl has a
#     `type` of `int` or `string`.
#  2. `harness generate`, then `git diff --exit-code fixtures/`. COVERAGE.md is not committed (parallel pull requests kept conflicting on it):
#     pull requests only check that `harness coverage -o <dir>` renders COVERAGE.md and coverage.json (per-language counts of
#     template/todo/n/a grammar rows and trap rows, for the badges) without error; both are published after merge by
#     .github/workflows/pages.yml (`harness coverage -site <dir>`: index.html and site.css rendered by html/template from the per-row data
#     in coverage.json, with the sources in harness/coverage/site/, plus shields.io endpoint JSONs under badges/: <lang>.json for the grammar
#     rows of a language, <lang>-<category>.json for each syntax category, and <lang>-traps.json; the color thresholds are in
#     harness/coverage/site.go).
#  3. Build and run the fixtures: `harness take-truth`, then `git diff --exit-code truth/`. Locally take-truth takes twice and compares
#     (`-twice`, the default: it catches ordering bugs without waiting for a diff), the second take reusing the builds of the first
#     (truth.Builds), so only the runs are done twice. In CI the determinism check is one take compared with the committed truth
#     (`take-truth -lang <lang> -twice=false`, then `git diff --exit-code truth/<lang>`), not two takes: the take is the longest part of
#     the step, and a nondeterministic fixture shows as a diff against the committed truth anyway.
#  4. The table-vs-run checks of the value flow (harness/truth/flowcheck.go).
#
# Pull requests and main. Only the Rust check has a split: on a pull request it checks the input index and takes the fixtures whose hash
# changed, on main it takes every fixture. The Go and Dart checks take every fixture of the language on a pull request and on main alike.
# `-skip-unchanged`, `-verify-inputs`, `-arch-only` and `-timings` are for `-lang rust` only (the command refuses them for another
# language); `-only` and `-twice` are for all three; `--no-todo` is for `check-grammar`.
#
# Rust: select, skip, verify. In CI most of the Rust take is the build, so what saves time is not building a fixture whose inputs did not
# change; the committed truth is the same with or without the flags. The input hash itself (what it covers, where it is recorded) is
# documented in harness/truth/inputs.go. `rust_take_mode` (scripts/ci/rust-mode.sh, tested by rust-mode_test.sh) chooses from
# GITHUB_EVENT_NAME: `pull_request` runs `-verify-inputs` and then `-skip-unchanged` (only the fixtures whose hash changed are taken; a
# change to the harness, rt.rs or the toolchain changes the shared hash and so retakes all); anything else (push to main,
# workflow_dispatch, schedule, a local run without the variable) takes every fixture. A full take stays the check of determinism and of
# the completeness of the hash: `-skip-unchanged` trusts the recorded hash. The log says the mode and the line `took N fixtures, left M as
# committed`, and the `-timings` summary is printed when anything was taken. No change to .github/workflows/ is needed (the checkout is the
# whole tree; the index is a committed file). The rows with `arch` (taken only on linux/amd64) are checked as inputs.go says; a failure
# prints the patch that makes the tree match (`check_clean` below), which a developer applies from the log.
#
# Toolchains. Pinned versions live in the repo (go.mod, the sdk pin in ci.yml and pubspec.yaml, rust-toolchain.toml, which also lists
# `rust-docs` in `components` since the runner's profile may be minimal). renovate opens no pull request for a toolchain: it lists a new Go,
# Rust or Dart SDK (grouped with `analyzer`) on the dependency dashboard (renovate.json), and a task moves the pin and takes the truth again
# in one pull request (the exception: a security update skips the dashboard approval and can still open one). That pull request is the event that
# makes check-grammar fail: the lister output changes, the table lacks a row. To also notice before a bump, a scheduled workflow (weekly,
# latest-stable.yml, on `schedule` and `workflow_dispatch`) runs the lister against the latest stable toolchain and fails when the list
# differs; it writes nothing and opens nothing: a failed run is the signal.
#
# Sourced by the job scripts. `group <name>` starts a log group named after the step (it closes the previous one), so that a failure
# still shows which check failed. The group is closed when the script ends, also on a failure.
cd "$(dirname "${BASH_SOURCE[0]}")/../.."

# Build the harness once; the steps call this binary instead of `go run`, which links it again each time. RUNNER_TEMP is unset locally: there
# the binary goes to a directory of its own, so that two worktrees running these scripts do not overwrite each other's binary.
HARNESS="${RUNNER_TEMP:-$(mktemp -d "${TMPDIR:-/tmp}/harness-ci.XXXXXX")}/harness"
go build -o "$HARNESS" ./harness/cmd/harness

_open=0
group() {
  if [ "$_open" = 1 ]; then echo "::endgroup::"; fi
  echo "::group::$1"
  _open=1
}
_close() {
  if [ "$_open" = 1 ]; then echo "::endgroup::"; fi
  _open=0
}
# A job runs several of these scripts one after the other on one runner: each says at its end, in CI, what is left of the disk.
_end() {
  _close
  if [ -n "${CI:-}" ]; then df -h . || true; fi
}
trap _end EXIT

# `check_clean <path>`: fails when the files under <path> differ from the commit (after `git add -N`, so new files count), and then
# prints the change as a patch in a block that can be applied: the truth of the rows that are for one machine only (the `arch` field,
# harness/truth/rust.go) can be taken only here, so a developer commits it from the log:
#   gh run view <run> --log-failed | scripts/ci/apply-patch-from-log.sh
check_clean() {
  git add -N "$1"
  if git diff --quiet -- "$1"; then
    return 0
  fi
  git diff --stat -- "$1" | tail -n 40
  echo "::error::$1 differs from the commit. The patch that makes it match is below (gzip, base64); apply it with scripts/ci/apply-patch-from-log.sh"
  echo "-----BEGIN PATCH-----"
  git diff --binary -- "$1" | gzip -9n | base64 | tr -d '\r'
  echo "-----END PATCH-----"
  return 1
}

# `latest_tag`: prints the newest `v*` tag of origin and fetches it (depth 1), so that `git archive <tag>` works in a shallow checkout.
# Prints nothing when there is no tag (a fork). Fails when origin cannot be asked (network, auth): that is not "no tag".
latest_tag() {
  local tag tags
  tags=$(git ls-remote --tags --refs origin 'v*') || {
    echo "::error::git ls-remote origin failed: cannot tell the latest tag" >&2
    return 1
  }
  tag=$(sed 's|.*refs/tags/||' <<<"$tags" | sort -V | tail -1)
  if [ -z "$tag" ]; then
    return 0
  fi
  git fetch --quiet --depth=1 origin "refs/tags/$tag:refs/tags/$tag" >&2
  echo "$tag"
}

# `fetch_tags <tag>...`: fetches the given tags of origin (depth 1: the tests of harness/truthdiff read only their trees). Prints the ones
# that origin does not have (a fork) on stderr and returns 1 when any is missing. Git's own message stays on stderr, so that a network error
# is told from a missing tag.
fetch_tags() {
  local tag missing=0
  for tag in "$@"; do
    if git fetch --quiet --depth=1 origin "refs/tags/$tag:refs/tags/$tag"; then
      continue
    fi
    echo "tag $tag could not be fetched from origin (not there, or see git's message above)" >&2
    missing=1
  done
  return "$missing"
}

# Whether /usr/bin/time is GNU time (`-v`), asked once per run.
_gnu_time=
gnu_time() {
  if [ -z "$_gnu_time" ]; then
    if [ -x /usr/bin/time ] && /usr/bin/time -v true >/dev/null 2>&1; then _gnu_time=yes; else _gnu_time=no; fi
  fi
  [ "$_gnu_time" = yes ]
}

# `timed_take <label> <args...>`: run the harness with the given arguments. Under GNU time (when /usr/bin/time is the GNU one) it then logs the
# maximum resident set size and the wall time of the run (`Maximum resident set size` is the peak of the biggest process of the run,
# not the sum of the processes). Without GNU time it runs the harness plainly. The status is the harness's.
timed_take() {
  local label=$1 rc=0 tf
  shift
  if gnu_time; then
    tf=$(mktemp)
    /usr/bin/time -v -o "$tf" "$HARNESS" "$@" || rc=$?
    awk -v l="$label" -F': ' '/Maximum resident set size/ {rss = int($2 / 1024)} /Elapsed \(wall clock\)/ {wall = $2} END {print l " peak RSS MB: " rss "; wall: " wall}' "$tf"
    rm -f "$tf"
  else
    "$HARNESS" "$@" || rc=$?
  fi
  return "$rc"
}

# `smoke_deps <lang> <name> <smoke dir>`, inside a generated directory: prepares the program's dependency for the build that follows in the
# same subshell (it can change the directory, export PUB_CACHE and redefine `rustc`); a program with none is left alone. meta.json
# says where the dependency is, except for bigdep, whose meta.json does not record its `biglib`. Go needs nothing for a `replace` of go.mod, and
# for a module cache of the program's own its environment; Dart needs the package config of the path package, or for a pub cache of the program's own the packages resolved in the
# application, where the build then runs; Rust needs the rlib, which `--extern` adds to the `rustc` that the build calls. The callers
# chain it with `&&`, which turns `set -e` off here: every failure is returned.
smoke_deps() {
  local lang=$1 name=$2 smoke=$3 dep app rlib
  dep=$(jq -r '.dependency.dir // empty' meta.json) || return
  if [ -z "$dep" ]; then
    [ -d biglib ] || return 0
    dep=biglib
  fi
  app=$(jq -r '.dependency.app // empty' meta.json) || return
  case "$lang" in
    go)
      if [ "$(jq -r '.dependency.kind // empty' meta.json)" = module-cache ]; then
        export GOMODCACHE="$PWD/$dep" GOPROXY=off GOFLAGS= GOWORK=off GOTOOLCHAIN=local
      fi
      ;;
    dart)
      if [ -n "$app" ]; then
        export PUB_CACHE="$PWD/$dep"
        cd "$app" && dart pub get --offline --enforce-lockfile || return
      else
        dart pub get --offline || return
      fi
      ;;
    rust)
      rlib="$smoke/lib$name.rlib"
      command rustc --edition=2024 --crate-type=rlib --crate-name="$dep" --color=never -o "$rlib" "$dep/src/lib.rs" || return
      eval "rustc() { command rustc --extern '$dep=$rlib' \"\$@\"; }"
      ;;
  esac
}

# `scale_smoke <lang> <build-fn>`: the smoke build: every shape at N = 1000 (int lane), ctxscc also with -calls 2, adapters, unwind, tables and funnel also with
# -place dep, and chain and dispatch at -n 1000 -pkgs 100, are generated and built in parallel, not run. A shape that does not build at 1000 gets a cap in scale.Limits, with the reason.
# <build-fn> is a function of the calling script, called as `<build-fn> <name> <smoke dir>` inside the generated directory.
# `smoke_deps` first prepares the dependency of a program that has one. `skip` lists, as <lang>:<shape>, the pairs that do not exist
# (Shape.Langs of harness/scale), separated by spaces; TestScaleSmokeShapes checks it.
scale_smoke() {
  local lang=$1 build=$2 smoke="$RUNNER_TEMP/scale-smoke-$1" shape i failed=0
  local pids=() names=()
  local skip="rust:unwind"
  group "Scale smoke: build every shape at N = 1000"
  rm -rf "$smoke"
  mkdir -p "$smoke"
  go build -o "$smoke/harness" ./harness/cmd/harness
  _smoke_one() { # <name> <gen-scale flags>
    local name=$1
    shift
    "$smoke/harness" gen-scale -lang "$lang" -n 1000 -type int -out "$smoke/$name" "$@" && (cd "$smoke/$name" && smoke_deps "$lang" "$name" "$smoke" && "$build" "$name" "$smoke")
  }
  for shape in chain scc callsites nest dispatch closure bigdep wide wrap recvswap treewalk ctxscc hooks recclosure twice wrapdep adapters unwind tables funnel visitor tostring cursors observed; do
    case " $skip " in *" $lang:$shape "*) continue ;; esac
    _smoke_one "$shape" -shape "$shape" >"$smoke/$shape.log" 2>&1 &
    pids+=($!)
    names+=("$shape")
  done
  _smoke_one ctxscc-k2 -shape ctxscc -calls 2 >"$smoke/ctxscc-k2.log" 2>&1 &
  pids+=($!)
  names+=("ctxscc-k2")
  _smoke_one adapters-dep -shape adapters -place dep >"$smoke/adapters-dep.log" 2>&1 &
  pids+=($!)
  names+=("adapters-dep")
  _smoke_one tables-dep -shape tables -place dep >"$smoke/tables-dep.log" 2>&1 &
  pids+=($!)
  names+=("tables-dep")
  _smoke_one funnel-dep -shape funnel -place dep >"$smoke/funnel-dep.log" 2>&1 &
  pids+=($!)
  names+=("funnel-dep")
  if [ "$lang" != rust ]; then
    _smoke_one unwind-dep -shape unwind -place dep >"$smoke/unwind-dep.log" 2>&1 &
    pids+=($!)
    names+=("unwind-dep")
  fi
  for shape in chain dispatch; do
    _smoke_one "$shape-p100" -shape "$shape" -pkgs 100 >"$smoke/$shape-p100.log" 2>&1 &
    pids+=($!)
    names+=("$shape-p100")
  done
  for i in "${!pids[@]}"; do
    if ! wait "${pids[$i]}"; then
      echo "::error::scale smoke: ${names[$i]} does not build at N = 1000"
      tail -n 40 "$smoke/${names[$i]}.log"
      failed=1
    fi
  done
  [ "$failed" = 0 ]
}

# `combos_take <lang> <set> <ids>`: take the truth of a combos set (`combos`, `combos-ret` or `combos-xmod`); <ids> is the fixture ids, one per line.
# With COMBOS_BATCH set the take runs in batches of that many ids: it starts one build per fixture at once, and that is too many
# processes for a runner (Dart was killed; Go and Rust batch too, with exit 143 seen for Go, whose cause the batch log is there to show). Every batch runs, so that one run shows all the failures; the status fails if any failed.
combos_take() {
  local lang=$1 set=$2 ids=$3
  if [ -z "${COMBOS_BATCH:-}" ]; then
    timed_take "combos take ($lang $set)" take-truth -lang "$lang" -set "$set" -twice=false
    return
  fi
  local failed=0 batch n=0 rc
  while [ -n "$ids" ]; do
    batch=$(echo "$ids" | sed -n "1,${COMBOS_BATCH}p" | paste -sd, -)
    ids=$(echo "$ids" | tail -n +"$((COMBOS_BATCH + 1))")
    n=$((n + 1))
    # The log of each batch (start, end, status, memory and process count) shows where a killed job (exit 143) stopped.
    echo "combos batch $n ($lang $set) start $(date +%T); $(free -m 2>/dev/null | awk '/^Mem:/ {print "mem used/total MB: " $3 "/" $2}')"
    rc=0
    timed_take "combos batch $n ($lang $set)" take-truth -lang "$lang" -set "$set" -twice=false -only "$batch" || rc=$?
    echo "combos batch $n ($lang $set) end $(date +%T) status $rc; processes: $(ps -e 2>/dev/null | tail -n +2 | wc -l)"
    [ "$rc" = 0 ] || failed=1
  done
  [ "$failed" = 0 ]
}

# `combos_mode <lang>`: the `combos` mode of scripts/ci/<lang>.sh (the `combos-<lang>` step). The generated combos
# files are compared with the commit, then the truth of the combos set is taken and compared. With no `combos/<lang>/fixtures` tree
# (no combination is committed yet) only reps.json is checked, so the mode passes trivially.
combos_mode() {
  local lang=$1
  group "Check the combos files ($lang)"
  "$HARNESS" gen-combos -lang "$lang"
  check_clean "combos/$lang"
  if [ ! -d "combos/$lang/fixtures" ]; then
    echo "no combos/$lang/fixtures: nothing more to check"
    return 0
  fi
  if [ "$lang" = dart ]; then
    group "dart pub get"
    (cd grammar/dart && dart pub get)
  fi
  group "Check the combos truth ($lang)"
  combos_take "$lang" combos "$(ls "combos/$lang/fixtures")"
  check_clean "combos/$lang"
  group "Check the combos grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set combos --no-todo
}

# `combos_ret_mode <lang>`: the return group of the combos step (CI choice A): the generated files of
# combos/<lang>/return are compared with the commit, then their truth is taken and compared. Nothing to do while the language has
# no combos/<lang>/return/fixtures.
combos_ret_mode() {
  local lang=$1
  group "Check the return-direction combos files ($lang)"
  "$HARNESS" gen-combos -lang "$lang" -dir ret
  check_clean "combos/$lang/return"
  if [ ! -d "combos/$lang/return/fixtures" ]; then
    echo "no combos/$lang/return/fixtures: nothing more to check"
    return 0
  fi
  group "Check the return-direction combos truth ($lang)"
  combos_take "$lang" combos-ret "$(ls "combos/$lang/return/fixtures")"
  check_clean "combos/$lang/return"
  group "Check the return-direction combos grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set combos-ret --no-todo
}

# `xmod_mode <lang>`: the `xmod` mode of scripts/ci/<lang>.sh (a step of `axes-xmod-<lang>`; Go: `combos-xmod-go`; G17): the truth of combos/<lang>/xmod (the
# contexts xmod and xwork: the callee is in another module with its own manifest) is taken and compared with the commit, then its files
# are checked. The build of a two-module fixture is a cargo, go or dart run per fixture. The generated files are
# compared with the commit here too (gen-combos -dir xmod). Nothing to do while combos/<lang>/xmod does not exist.
xmod_mode() {
  local lang=$1
  if [ ! -d "combos/$lang/xmod" ]; then
    echo "no combos/$lang/xmod: nothing to check"
    return 0
  fi
  if [ "$lang" = dart ]; then
    group "dart pub get"
    (cd grammar/dart && dart pub get)
  fi
  if [ "$lang" != rust ]; then # the Rust fixtures are generated with the base set (gen-combos -lang rust)
    group "Check the xmod combos files ($lang)"
    "$HARNESS" gen-combos -lang "$lang" -dir xmod
    check_clean "combos/$lang/xmod"
  fi
  group "Check the xmod combos truth ($lang)"
  combos_take "$lang" combos-xmod "$(ls "combos/$lang/xmod/fixtures" | grep -v @)" # <id>@xwork is taken with <id>
  check_clean "combos/$lang/xmod"
  group "Check the xmod combos grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set combos-xmod
}

# `async_mode <lang>`: the `async` mode of scripts/ci/<lang>.sh (the `combos-async-<lang>` step, G18): the truth of combos/<lang>/async (the
# contexts whose body runs inside an async or concurrent callee, in both directions) is taken twice and each take is compared with the
# commit, so the two takes are equal to each other and to the commit (the rows must be deterministic: the take itself runs every variant 3
# times per source value), then its files are checked. Nothing to do while combos/<lang>/async does not exist.
# `async_mode <lang> <shard> <shards>` takes every <shards>th fixture, from the <shard>th (1-based), so that a job can stay under its time limit
# (the files and the grammar are checked whole by each shard; the take of a fixture does not depend on the others).
async_mode() { tree_mode async "$@"; }

# `dyn_mode <lang> [<shard> <shards>]`: the `combos-dyn-<lang>` step (G22: the callee is reached by a dynamic call: reflect, dynamic,
# Function.apply, dyn Any), the same checks as async_mode on combos/<lang>/dyn.
dyn_mode() { tree_mode dyn "$@"; }

# `nest_mode <lang> [<shard> <shards>]`: a `small-<lang>` step (G23: a context inside a context), the same checks on combos/<lang>/nest.
nest_mode() { tree_mode nest "$@"; }

# `try_mode <lang> [<shard> <shards>]`: a `small-<lang>` step (TRY-a: the body sits inside exception handling), the same checks on combos/<lang>/try.
try_mode() { tree_mode try "$@"; }

# `tree_mode <tree> <lang> <shard> <shards>`: the checks of a tree that holds both directions (async, dyn, nest, try).
tree_mode() {
  local tree=$1 lang=$2 shard=${3:-1} shards=${4:-1} pass
  if [ ! -d "combos/$lang/$tree" ]; then
    echo "no combos/$lang/$tree: nothing to check"
    return 0
  fi
  if [ "$lang" = dart ]; then
    group "dart pub get"
    (cd grammar/dart && dart pub get)
  fi
  group "Check the $tree combos files ($lang)" # the generated files are compared with the commit too
  "$HARNESS" gen-combos -lang "$lang" -dir "$tree"
  check_clean "combos/$lang/$tree"
  for pass in 1 2; do
    group "Check the $tree combos truth ($lang, take $pass of 2)"
    combos_take "$lang" "combos-$tree" "$(ls "combos/$lang/$tree/fixtures" | grep -v -e "--ret\$" | awk -v s="$shard" -v n="$shards" 'NR % n == s % n')"
    check_clean "combos/$lang/$tree"
  done
  group "Check the $tree combos grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set "combos-$tree" --no-todo
}

# `programs_shard <lang> <shard> <shards>`: the programs of programs/<lang> that shard <shard> (1-based) of <shards> takes, one per line. The
# programs are spread by their `pairs` in programs/<lang>/_meta.json (0 when a program has none): the largest first, each to the lightest
# shard, ties by name (and to the lowest shard). So a new program finds its place without a change of ci.yml.
programs_shard() {
  local lang=$1 shard=$2 shards=$3 meta=programs/$1/_meta.json d name pairs list=""
  for d in programs/"$lang"/*/; do
    name=$(basename "$d")
    case "$name" in truth | _* | "*") continue ;; esac # the rule of ptake.Take (harness/programs/ptake): not programs
    pairs=0
    if [ -f "$meta" ]; then
      pairs=$(jq -r --arg name "$name" '.programs[$name].pairs // 0' "$meta") || return 1
    fi
    list+="$pairs $name"$'\n'
  done
  printf '%s' "$list" | LC_ALL=C sort -k1,1nr -k2,2 | awk -v s="$shard" -v n="$shards" '
    { light = 1; for (i = 2; i <= n; i++) if (load[i] + 0 < load[light] + 0) light = i
      load[light] += $1; if (light == s) print $2 }'
}

# `programs_mode <lang> [<shard> <shards>]`: the programs (G15, G19): the generated programs are compared with the commit, then the truth of each
# program of the shard is taken, one program per command so that the log has a timing line per program ("programs <lang> <name>: N s"), and compared.
# A program with an async context is taken 3 times inside the command (harness/programs/ptake). Nothing to do while the language has no
# programs/<lang>. Go, Dart and Rust have a take.
# The shards are those of programs_shard; no argument runs everything. Every shard compares the generated programs, and shard 1 runs the
# grammar check.
programs_mode() {
  local lang=$1 shard=${2:-1} shards=${3:-1} names
  check_shard "$shard" "$shards"
  if [ ! -d "programs/$lang" ]; then
    echo "no programs/$lang: nothing to check"
    return 0
  fi
  names=$(programs_shard "$lang" "$shard" "$shards") || return 1
  if [ "$lang" = dart ]; then
    group "dart pub get"
    (cd grammar/dart && dart pub get)
  fi
  group "Check the programs ($lang)"
  "$HARNESS" gen-programs -lang "$lang"
  check_clean "programs/$lang"
  group "Check the programs truth ($lang, shard $shard of $shards)"
  local name start
  for name in $names; do
    start=$SECONDS
    "$HARNESS" take-truth -lang "$lang" -set programs -only "$name" -twice=false
    echo "programs $lang $name: $((SECONDS - start)) s"
  done
  check_clean "programs/$lang"
  [ "$shard" = 1 ] || return 0
  group "Check the programs grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set programs --no-todo
}

# The command SPEC §11 gives a user of axes/dart: the committed lock and the committed pub cache resolve it, with no network. It runs on a
# temporary copy with the same relative layout, so the tree stays as it is.
check_axes_dart_pub_get() (
  tmp=$(mktemp -d "${TMPDIR:-/tmp}/axes-pub.XXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  git ls-files -z -co --exclude-standard -- axes/dart/pubspec.yaml axes/dart/pubspec.lock harness/rt/dart harness/rt/dart-pubcache |
    tar -cf - --null -T - | tar -xf - -C "$tmp"
  cd "$tmp/axes/dart"
  PUB_CACHE="$PWD/../../harness/rt/dart-pubcache" dart pub get --offline --enforce-lockfile
)

# `axes_mode <lang>`: an `axes-programs-go` or `axes-xmod-<lang>` step (G24): the generated fixtures of axes/<lang> are compared with the commit, then the truth is taken
# twice and each take is compared with the commit (so the two takes are equal to each other and to the commit), then the set is checked.
# The log says the seconds of each part ("axes <lang> take N: S s"). Nothing to do while the language has no templates/<lang>/axes.
axes_mode() {
  local lang=$1 pass start
  if [ ! -d "templates/$lang/axes" ]; then
    echo "no templates/$lang/axes: nothing to check"
    return 0
  fi
  if [ "$lang" = dart ]; then
    group "dart pub get"
    (cd grammar/dart && dart pub get)
    group "Resolve axes/dart with the committed pub cache"
    check_axes_dart_pub_get
  fi
  group "Check the axes files ($lang)"
  "$HARNESS" gen-axes -lang "$lang"
  check_clean "axes/$lang"
  if [ "$lang" = go ]; then
    # `go vet ./...` of the root does not reach a fixture that is a module of its own (docs/SPEC.md §11).
    group "Vet the fixtures that are modules of their own"
    for mod in axes/go/fixtures/*/go.mod; do
      GOMODCACHE="$PWD/harness/rt/go-modcache" GOPROXY=off go vet -C "${mod%/go.mod}" ./...
    done
    check_clean harness/rt/go-modcache
  fi
  for pass in 1 2; do
    group "Check the axes truth ($lang, take $pass of 2)"
    start=$SECONDS
    "$HARNESS" take-truth -lang "$lang" -set axes -twice=false
    echo "axes $lang take $pass: $((SECONDS - start)) s"
    check_clean "axes/$lang"
  done
  group "Check the axes grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set axes --no-todo
}

# `codegen_mode <lang>`: a `small-<lang>` step (G29): the generated fixtures of codegen/<lang> are compared with the commit, then the truth is taken
# twice and each take is compared with the commit (so the two takes are equal to each other and to the commit), then the set is checked.
# The log says the seconds of each part ("codegen <lang> take N: S s"). Nothing to do while the language has no templates/<lang>/codegen.
codegen_mode() {
  local lang=$1 pass start
  if [ ! -d "templates/$lang/codegen" ]; then
    echo "no templates/$lang/codegen: nothing to check"
    return 0
  fi
  if [ "$lang" = dart ]; then
    group "dart pub get"
    (cd grammar/dart && dart pub get)
  fi
  group "Check the codegen files ($lang)"
  "$HARNESS" gen-codegen -lang "$lang"
  check_clean "codegen/$lang"
  for pass in 1 2; do
    group "Check the codegen truth ($lang, take $pass of 2)"
    start=$SECONDS
    "$HARNESS" take-truth -lang "$lang" -set codegen -twice=false
    echo "codegen $lang take $pass: $((SECONDS - start)) s"
    check_clean "codegen/$lang"
  done
  group "Check the codegen grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set codegen --no-todo
}

# `stdlib_mode <lang> [<shard> <shards>]`: a `small-<lang>` step (G16, G20): the generated stdlib/<lang> files are compared with the commit and the
# set is checked, and (every language) the truth is taken again and compared with the commit. Nothing to do while the language has no templates/<lang>/stdlib.
# The take is per kind: shard <shard> (1-based) of <shards> takes every <shards>th kind (the files and the grammar are checked whole by each shard),
# so that a job can stay under its time limit as the kinds grow.
stdlib_mode() {
  local lang=$1 shard=${2:-1} shards=${3:-1} kinds
  if [ ! -d "templates/$lang/stdlib" ]; then
    echo "no templates/$lang/stdlib: nothing to check"
    return 0
  fi
  group "Check the stdlib files ($lang)"
  "$HARNESS" gen-stdlib -lang "$lang"
  check_clean "stdlib/$lang"
  if [ "$lang" = dart ]; then # the take asks the analyzer of grammar/dart for the receiver types its text matching does not know
    group "dart pub get"
    (cd grammar/dart && dart pub get)
  fi
  kinds=$(ls "templates/$lang/stdlib" | sed -n 's/\.json$//p' | { grep -v '^na$' || true; } | awk -v s="$shard" -v n="$shards" 'NR % n == s % n' | paste -sd, -)
  group "Check the stdlib truth ($lang, shard $shard of $shards: $kinds)"
  if [ -n "$kinds" ]; then
    "$HARNESS" take-truth -lang "$lang" -set stdlib -only "$kinds" -twice=false
  fi
  check_clean "stdlib/$lang"
  group "Check the stdlib grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set stdlib
}

# `check_shard <shard> <shards>` fails unless both are positive integers and shard is in 1..shards, so that a mistyped mode is an error
# and does not run as a shard.
check_shard() {
  case "$1$2" in *[!0-9]* | "") echo "error: shard '$1' and shards '$2' must be integers (a mistyped mode?)" >&2; exit 2 ;; esac
  if [ "$1" -lt 1 ] || [ "$1" -gt "$2" ]; then
    echo "error: shard $1 is not in 1..$2" >&2
    exit 1
  fi
}

# `shard_packages <packages> <shard> <shards>` prints every <shards>th package of the sorted list, from the <shard>th (1-based).
shard_packages() {
  printf '%s\n' "$1" | awk -v s="$2" -v n="$3" 'NR % n == s % n'
}

# `shard_packages_check <packages> <shards>` fails unless the shards together list each package exactly once.
shard_packages_check() {
  local want got s
  want=$(printf '%s\n' "$1" | sort)
  got=$(for s in $(seq 1 "$2"); do shard_packages "$1" "$s" "$2"; done | sort)
  if [ "$want" != "$got" ]; then
    echo "::error::the $2 shards do not list every package exactly once"
    diff <(printf '%s\n' "$want") <(printf '%s\n' "$got") || true
    exit 1
  fi
}
