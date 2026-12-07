# Following new stable language releases

What to do when the `latest-stable` workflow (`.github/workflows/latest-stable.yml`) fails, and how the pinned toolchains move. The design reason is in DESIGN.md §0.1 (versions are pinned and recorded) and §6 (CI).

## 1. What the workflow checks, and how to read a failure

The workflow runs every Monday 03:17 UTC and on `workflow_dispatch`. It is outside the 10-minute budget of `ci.yml`. It writes nothing and opens nothing: **a failed run is the signal.**

It checks one thing: that the lists of syntax kinds that the listers print under the latest stable toolchain are the committed ones. It does not compile fixtures and does not take truth. Each job runs a lister, overwrites the committed list, and fails on `git diff --exit-code`:

| Job | Toolchain | Lister | Files compared |
|---|---|---|---|
| `go` | `go-version: stable`, `GOTOOLCHAIN=local` (the toolchain that `go.mod` names is not used) | `go run ./grammar/go`, and with `-operators` | `grammar/go/kinds.txt`, `operators.txt` |
| `dart` | setup-dart `sdk: stable`; `analyzer` stays at the version of `pubspec.lock` | `dart run bin/list_kinds.dart` in `grammar/dart` | everything under `grammar/dart/` |
| `rust` | `RUSTUP_TOOLCHAIN=stable` with `rust-docs`, over the pinned `rust-toolchain.toml` | `go run ./grammar/rust` | `grammar/rust/kinds.txt` |

To read a failure, open the failed job's log. The step prints the version (`go version`, `dart --version`, `rustc --version`), then the `git diff`:

- a line **added** to a `kinds.txt` is a new syntax kind (a new AST node, a new production of the Rust Reference). It needs a row (section 3);
- a line **removed** is a kind the toolchain dropped or renamed. Its row (or its `kind`) has to follow;
- a diff in `operators.txt` is a new or removed operator variant.

A new kind is the common case. A change that is not about kinds (a fixture that no longer compiles, a truth row that differs) is **not seen by this workflow**: it shows only when the pin is bumped and `ci.yml` runs on the bump pull request (section 2).

### Reproducing it locally

Use the toolchain of the failed run, and run what the job runs from the repository root:

```
# Go: the stable release, not the one in go.mod
GOTOOLCHAIN=local go version        # must print the version of the log; install it first (go install golang.org/dl/<version>@latest)
GOTOOLCHAIN=local go run ./grammar/go > grammar/go/kinds.txt
GOTOOLCHAIN=local go run ./grammar/go -operators > grammar/go/operators.txt
git diff grammar/go/

# Dart: the SDK of the log, in PATH
(cd grammar/dart && dart pub get && dart run bin/list_kinds.dart > kinds.txt && git diff .)

# Rust: the stable toolchain with the Reference
RUSTUP_TOOLCHAIN=stable rustup toolchain install stable --profile minimal --component rust-docs
RUSTUP_TOOLCHAIN=stable go run ./grammar/rust > grammar/rust/kinds.txt
git diff grammar/rust/
```

`git checkout grammar/` puts the committed lists back. For the fixtures and truth under the new toolchain, run the commands of section 3 with that toolchain in PATH (Rust: `RUSTUP_TOOLCHAIN=<version>`).

## 2. How the pins move

| Language | Pin | What reads it |
|---|---|---|
| Go | the `toolchain` line of `go.mod` (`toolchain go1.27.4`); the `go` line is the language version | `setup-go` with `go-version-file: go.mod`, and every local `go` command |
| Dart | `sdk:` in `.github/workflows/ci.yml` (two places, with the `# renovate: datasource=dart-version depName=dart` comment); the lower bound `sdk: ^3.14.0` in `grammar/dart/pubspec.yaml` and `harness/rt/dart/pubspec.yaml` is the language version | `setup-dart` |
| Rust | `channel` in `rust-toolchain.toml` (an exact version such as `1.100.0`, with `rust-docs`); the `edition` of the fixtures' `Cargo.toml` is the language version | `rustup toolchain install` in CI, `scripts/ci/rust.sh` (reads `channel`), every `cargo`/`rustc` run in the repository |

Renovate proposes the bumps (`renovate.json`): the Go and Rust pins by its built-in managers, the Dart `sdk:` by a regex manager on `ci.yml`. The Dart SDK and `analyzer` are grouped in one pull request, because the Dart kind list follows the analyzer version.

A bump pull request is where fixtures and truth are checked under the new toolchain, because `ci.yml` then runs everything with it. It has to contain, together:

1. **The new lists**: `grammar/<lang>/kinds.txt` (and `operators.txt`) as the lister now prints them.
2. **The rows** for each new kind (section 3), so `check-grammar -lang <lang> --no-todo` passes. A bump that leaves a `todo` row fails CI.
3. **The language version**, when the toolchain moves it (`go` line, Dart lower bound, Rust edition). Do not change a row's key for it (`.claude/rules/truth-keys.md`).
4. **The retaken truth**: `take-truth` for the language, with its `_meta.json` (`toolchain`, `lang_version`). `truth-diff` reads the change of `_meta.json` as the reason `toolchain-update` for truth rows whose `verdict` or fields changed. When the title does not say so, add a `Truth-Reason: <class>` trailer to a commit (`.claude/rules/truth-reason.md`): `toolchain-update` for a retake that changes old rows, `new-syntax` for the rows of new kinds.
5. **The label**: `minor` (`feature` for `release.yml`) only when the pull request changes the truth (`truth/`, `perf/`, fixtures, the row format). A bump that leaves the truth byte-identical has no label, and the release is a patch. Never `major`.

A pull request of a bump that moves the Rust toolchain changes the shared input hash of `truth/rust/_inputs.json` (the `rustc -vV` output is in it), so CI retakes every Rust fixture. That is expected.

When the latest-stable run is red but the pin is not bumped yet, nothing is wrong on main. Either do the bump (Renovate may have opened it already) or leave the run red until the release is adopted.

## 3. Adding rows for a new syntax kind

All commands run from the repository root, with the new toolchain in PATH (Dart: after the operator's `PATH` setup). Use `-lang go|dart|rust`.

1. **List**: rewrite the list as in section 1 and keep it. Go and Rust: `go run ./grammar/<lang> > grammar/<lang>/kinds.txt` (`-operators` for Go's `operators.txt`; Rust's `operators.txt` is made with `go run ./grammar/rust -operators > grammar/rust/operators.txt`). Dart: `dart run bin/list_kinds.dart > kinds.txt` in `grammar/dart`.
2. **Find the missing rows**: `go run ./harness/cmd/harness check-grammar -lang <lang>`. It names each listed kind without a row and each row whose kind is no longer listed.
3. **Write the rows** in `templates/<lang>/` (rows, the template of the fixture, and the meaning-table entry for value flow, as DESIGN.md §1, §4 and `templates/<lang>/` show for the existing ones). Start from the row of the closest existing kind. For a Rust production that is a part or an alternation of others, or a split by operator, DESIGN.md §1.3 gives the fixed reasons and the machine splits.
4. **Generate**: `go run ./harness/cmd/harness generate -lang <lang>`, and read the diff of `fixtures/<lang>`.
5. **Take truth** for the new fixtures only: `go run ./harness/cmd/harness take-truth -lang <lang> -only <fixture globs>`. It also runs the value-flow check of those fixtures. Never write truth by hand. CI runs the full take and compares it with the committed truth.
6. **Check again**: `check-grammar -lang <lang> --no-todo` (as CI runs it).

If the new toolchain also changed old truth, `take-truth` for the language shows it as a diff of `truth/<lang>/`; that is a `toolchain-update` (section 2, item 4).

### When a kind may be `n/a`

`n/a` always has a reason, and **only for a reason the language causes**: the kind has no control flow or calls of its own (lexical, a part covered by another row, an alternation), or it cannot be run in a fixture because of the language (a reserved form that does not compile in the edition, a lazy initializer that runs once per process). "Hard" is not a reason.

A cell that the **harness** cannot take (a probe step, a resolver pattern, a build step that is missing) is `todo` with its reason, never `n/a`. Because CI runs `check-grammar --no-todo`, a bump pull request that merges with a `todo` is not possible: either the harness gets the missing part in the same stack, or the bump waits.

Do not loosen a take check to make a new kind pass (for implicit calls, a listed kind that is not observed is allowed, and an observed implicit call that no listed kind claims fails). Fix the row's `implicit_calls` or the resolver instead.

## 4. The toolchain and the committed truth

The committed truth is taken with the version that CI uses, and it is recorded in `truth/<lang>/_meta.json` (`toolchain`, `lang_version`; for Rust also `edition` and `overflow_checks`). **A local toolchain of another version can give different truth**: `take-truth` then shows a diff that is not a change of yours, or `check-grammar` shows another list. Before you retake or commit truth, check that `go version`, `dart --version` and `rustc --version` print the version in `_meta.json`.

- Go: `go.mod` `toolchain` makes `go` fetch the pinned toolchain itself, unless `GOTOOLCHAIN=local`.
- Dart: the developer's `dart` is pinned to CI's version by the operator, so a developer is not affected. On another machine, install the version of `ci.yml`.
- Rust: `rust-toolchain.toml` makes rustup use the pin in the repository. `RUSTUP_TOOLCHAIN` overrides it (the `latest-stable` workflow does this on purpose); unset it for a retake that you commit.

The Rust truth must be the same on the Mac that commits it and on the Linux that checks it, which is why the `host:` line of `rustc -vV` is not part of the input hash (DESIGN.md §6).
