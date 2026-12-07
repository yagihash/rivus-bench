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

To see what changed between two pins, read the release body of the newer tag, or run it for any two refs (needs Go and git, no network):

```
go run ./harness/cmd/harness truth-diff -old v0.4.0 -new v0.5.0 -format md
go run ./harness/cmd/harness truth-diff -old v0.4.0 -new v0.5.0 -format json   # for a script
```

The report lists rows `added`, `removed`, `moved` (the same row at other positions), with a changed `verdict`, or with other `fields` changed, each with the reason. Rows are matched by their keys, which do not change unless the row's meaning does (DESIGN.md §3 "Row keys"). For a ratchet baseline this means: `moved` is the same row, so the baseline only re-keys positions and no row is lost; `added` rows are new to the baseline; `removed` appears only for a key listed in `release/key-changes.json`; a `verdict` change is a corrected truth, and your score on that row may change with it. How the report is made: DESIGN.md §5a.

**Version numbers.** The rule today (pending the owner's decision, [docs/G12-PLAN.md](docs/G12-PLAN.md) §4 and §8): a tag that changes the truth is a minor version, any other tag is a patch (semver, set by tagpr). The number does not say which rows changed; read the report.

Scale generators (programs of a chosen size N with value-flow truth): [docs/SCALE.md](docs/SCALE.md).

The coverage table is published after each merge to main: <https://yagihash.github.io/rivus-bench/> (`COVERAGE.md` is not committed).

**CI.** The commands CI runs are in `scripts/ci/` (`go.sh`, `dart.sh`, `rust.sh`); run one locally with the toolchain installed (it needs `RUNNER_TEMP` set). `.github/workflows/ci.yml` only has triggers, permissions, toolchain setup and actions, so changing what CI checks means changing `scripts/ci/`, not the workflow.
