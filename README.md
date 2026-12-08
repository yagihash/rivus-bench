# rivus-bench

A benchmark with ground truth for static analysis tools of Go, Dart and Rust. The fixtures and the truth are generated and taken by running
them; see [docs/DESIGN.md](docs/DESIGN.md).

Dart calls to constructors without a body cannot be observed (no probe fits in them): `truth/dart/_bodiless_ctors.json` lists their declarations, and their calls are rows of `truth/dart/*.calls.jsonl` marked `"derived": "static"`, read from the source and not observed by running (DESIGN.md §3).

| | Go | Dart | Rust |
|---|---|---|---|
| all | [![go](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo.json)](https://yagihash.github.io/rivus-bench/) | [![dart](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart.json)](https://yagihash.github.io/rivus-bench/) | [![rust](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust.json)](https://yagihash.github.io/rivus-bench/) |
| statements | [![go-statements](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-statements.json)](https://yagihash.github.io/rivus-bench/) | [![dart-statements](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-statements.json)](https://yagihash.github.io/rivus-bench/) | [![rust-statements](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-statements.json)](https://yagihash.github.io/rivus-bench/) |
| expressions | [![go-expressions](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-expressions.json)](https://yagihash.github.io/rivus-bench/) | [![dart-expressions](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-expressions.json)](https://yagihash.github.io/rivus-bench/) | [![rust-expressions](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-expressions.json)](https://yagihash.github.io/rivus-bench/) |
| declarations | [![go-declarations](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-declarations.json)](https://yagihash.github.io/rivus-bench/) | [![dart-declarations](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-declarations.json)](https://yagihash.github.io/rivus-bench/) | – |
| types | [![go-types](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-types.json)](https://yagihash.github.io/rivus-bench/) | [![dart-types](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-types.json)](https://yagihash.github.io/rivus-bench/) | [![rust-types](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-types.json)](https://yagihash.github.io/rivus-bench/) |
| patterns | – | [![dart-patterns](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-patterns.json)](https://yagihash.github.io/rivus-bench/) | [![rust-patterns](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-patterns.json)](https://yagihash.github.io/rivus-bench/) |
| async | – | [![dart-async](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-async.json)](https://yagihash.github.io/rivus-bench/) | – |
| items | – | – | [![rust-items](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-items.json)](https://yagihash.github.io/rivus-bench/) |
| paths | – | – | [![rust-paths](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-paths.json)](https://yagihash.github.io/rivus-bench/) |
| attributes | – | – | [![rust-attributes](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-attributes.json)](https://yagihash.github.io/rivus-bench/) |
| macros | – | – | [![rust-macros](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-macros.json)](https://yagihash.github.io/rivus-bench/) |
| traps | [![go-traps](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-traps.json)](https://yagihash.github.io/rivus-bench/) | [![dart-traps](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-traps.json)](https://yagihash.github.io/rivus-bench/) | [![rust-traps](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Frust-traps.json)](https://yagihash.github.io/rivus-bench/) |

## Using a version

The unit of use is a tag, for example `v0.5.0`:

```
git clone --branch v0.5.0 --depth 1 https://github.com/yagihash/rivus-bench
# or the archive: https://github.com/yagihash/rivus-bench/archive/refs/tags/v0.5.0.tar.gz
# or a submodule:
git submodule add https://github.com/yagihash/rivus-bench bench && git -C bench checkout v0.5.0
```

A commit between tags (a fix that is not released yet) is pinned by its SHA: `git -C bench checkout <40-hex-sha>`, or `https://github.com/yagihash/rivus-bench/archive/<sha>.tar.gz`. A tag and a SHA do not move (releases are not re-tagged); a branch does, so do not pin `main`.

What to read: `truth/<lang>/` (the rows), `perf/` (the scale programs) and `truth/<lang>/_meta.json` (the toolchain the truth was taken with).
`programs/<lang>/` has the synthetic programs (layers stacked, several sources and sinks each) with their flow and calls truth in `programs/<lang>/truth/`; DESIGN.md §5d says what a row means.

To see what changed between two pins, read the release body of the newer tag, or run it for any two refs (needs Go and git, no network):

```
go run ./harness/cmd/harness truth-diff -old v0.4.0 -new v0.5.0 -format md
go run ./harness/cmd/harness truth-diff -old v0.4.0 -new v0.5.0 -format json   # for a script
```

Each release has the full report as assets, `truth-diff-<prev>-<tag>.md` and `.json` (and `_checksums.txt`); the release body has only the summary (counts, reasons and digests). A release made before the assets existed has no assets: run the command above. The assets are checked in two ways:

```
gh release verify v0.6.0 --repo yagihash/rivus-bench                 # the release attestation (immutable releases)
gh release verify-asset v0.6.0 truth-diff-v0.5.1-v0.6.0.json --repo yagihash/rivus-bench
gh attestation verify truth-diff-v0.5.1-v0.6.0.json --repo yagihash/rivus-bench \
  --signer-workflow yagihash/rivus-bench/.github/workflows/tagpr.yml   # the build provenance
```

The report lists rows `added`, `removed`, `moved` (the same row at other positions), with a changed `verdict`, or with other `fields` changed, each with the reason. Rows are matched by their keys, which do not change unless the row's meaning does (DESIGN.md §3 "Row keys"). For a ratchet baseline this means: `moved` is the same row, so the baseline only re-keys positions and no row is lost; `added` rows are new to the baseline; `removed` (not `ambiguous`) appears only for a key listed in `release/key-changes.json`; for calls and cfg rows whose count changed in a shape, the report lists the old rows as `removed` and the new as `added`, all marked `ambiguous`, and only the surplus of removed over added is a lost row (what `-check-keys` checks); a `verdict` change is a corrected truth, and your score on that row may change with it. How the report is made: DESIGN.md §5a.

**Version numbers.** Semver from tagpr. A tag that changes the truth is minor; any other tag is a patch. The major version is not raised for now: the project stays at `v0.x`. CI fails a release PR that raises the major version, one that is a patch while the truth changed since the latest tag, and one that is a minor while the truth did not change (remove the `tagpr:minor` label from the release PR, or the `minor` label from the merged PRs). The release body has, for each kind of truth (calls, cfg, coverage, flow, lists, perf), a digest of its position-free rows and the counts of rows added, removed and changed (changed is split into moved, verdict and fields). How to read it: if rows were only added, extend your baseline; if rows were removed or a verdict changed, the baseline needs a look. The same table is printed by `truth-diff -format md`, and `truth-diff -digest -new <ref>` prints the digests of one ref.

**Combos (G13).** `combos/<lang>/` holds the syntax of a base row written inside a context (a called function, a closure, a method, a second file, a second package, ...): `fixtures/`, `truth/<fixture>.flow.jsonl` and `.calls.jsonl`, and `reps.json` (which flows of a row are used). A combo row has the fields `ctx` (the context), `combo` (`<lang>-<fixture>@<ctx>`) and, in a flow row, `hops` (the edges between the source and the sink: `arg-param`, `capture`, `field-store`, ...). `truth-diff` reports them as the kinds `combo-flow` and `combo-calls`; the coverage cells are `<lang>-<fixture>@<ctx>` in `coverage.json` under `combos`. What they are and how they are made: docs/DESIGN.md §5b.

To find every row of one construct in one context, grep the `combo` string; it matches the flow rows and the calls rows:

```
grep -h '"combo":"go-arraytype@closure"' combos/go/truth/*.jsonl    # flow and calls rows of one construct in one context
grep -l '@closure"' combos/go/truth/*.jsonl                             # every construct that has a closure combo
```

The combos come one language at a time, each language with its own minor tag, so widen a ratchet one language at a time: take a tag, add the `combos/<lang>/` rows of that language to the baseline (`added` rows are new to it, and the `combo` string is the key to match on), and leave the other languages until their tag. A combo row of a later tag is never a re-keyed old row: base rows do not change when combos are added. The first tag that has combos for a language reports them as `added` rows of the combo kinds with the reason `new-program`.

**Return direction (G14).** `combos/<lang>/return/` holds the same representatives with the value going the other way: the callee runs the syntax and returns the result, and the caller passes it to the sink. A row has the fields of a combo row and also `dir` (`"ret"`; a G13 row has no `dir`), its `combo` ends in `:ret` (`go-ifstmt--if@closure:ret`) and its `hops` end with `return-result` (the `field`, `elem` and `ref` contexts store the result and read it back instead). `truth-diff` reports them as the kinds `combo-ret-flow` and `combo-ret-calls`; the coverage cells are `<lang>-<fixture>@<ctx>:ret` in `coverage.json` under `combos_ret`. The 14 Rust fixtures whose value reaches the sink only through `fmt` or `Drop` are `n/a`, and so is Dart `ref`. What they are and how they are made: docs/DESIGN.md §5c.

```
grep -h '"combo":"go-arraytype@closure:ret"' combos/go/return/truth/*.jsonl    # flow and calls rows of one construct in one context, return direction
grep -l ':ret"' combos/go/return/truth/*.jsonl                                  # every construct that has a return combo
```

These may find nothing until the rows of a language are released: they come one language at a time, Go, then Dart, then Rust, each with its own minor tag, and the same advice as for the combos holds (widen a ratchet one language at a time; the `combo` string, with its `:ret`, is the key). `grep '@closure"'` finds the argument direction only.

Scale generators (programs of a chosen size N with value-flow truth): [docs/SCALE.md](docs/SCALE.md).

Following new stable Go, Dart and Rust releases (the `latest-stable` workflow, the pins, new kinds): [docs/LATEST-STABLE.md](docs/LATEST-STABLE.md).

The coverage table is published after each merge to main: <https://yagihash.github.io/rivus-bench/> (`COVERAGE.md` is not committed).

**Toolchain.** The committed truth is taken with CI's toolchain (`go.mod`, the `sdk:` pin in `ci.yml`, `rust-toolchain.toml`). `take-truth` and `check-scale` print a warning to stderr when your local Go, Dart or Rust differs from the one in `_meta.json`: what you take then may differ from CI's, and CI's is authoritative.

**CI.** The commands CI runs are in `scripts/ci/` (`go.sh`, `dart.sh`, `rust.sh`); run one locally with the toolchain installed (it needs `RUNNER_TEMP` set). `.github/workflows/ci.yml` only has triggers, permissions, toolchain setup and actions, so changing what CI checks means changing `scripts/ci/`, not the workflow.
