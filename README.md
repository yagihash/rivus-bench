# rivus-bench

A benchmark with ground truth for static analysis tools of Go, Dart and Rust. Each language's syntax kinds are listed from its toolchain, a small fixture program is generated for each, and the truth (control flow, observed calls, value flow) is taken by running the fixtures. The specification, the contract with a tool that reads the truth, is [docs/SPEC.md](docs/SPEC.md).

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

A commit between tags is pinned by its SHA: `git -C bench checkout <40-hex-sha>`, or `https://github.com/yagihash/rivus-bench/archive/<sha>.tar.gz`. A tag and a SHA do not move; a branch does, so do not pin `main`.

What to read: `truth/<lang>/` (the rows), `axes/` (pairs of a flow and its control by precision axis: 9 axes and 103 variants per language, Go and Dart's `callback` and `twice` axes of 20 more, Go and Rust's `chan` axis of 5 more, Dart's `hostdep`, `throwstd`, `throwdep`, `stream` and `interp` axes of 24 more and Go's `options`, `writer`, `defer`, `dep`, `request`, `fnval` and `depfield` axes of 77 more, and the `field` axis of 37 variants in Go, 43 in Dart and 37 in Rust, and the `index` axis of 41 variants in Go, 50 in Dart and 41 in Rust, and the `overwrite` axis of 10 variants in Go, 8 in Dart and 8 in Rust, and the `closure` axis of 19 variants in Go, 22 in Dart and 19 in Rust, and the `depth` axis of 39 variants in Go, 31 in Dart and 31 in Rust, and the `late` axis of 8 variants in Go, 7 in Dart and 9 in Rust, and the `bystander` axis of 10 variants in Go, 12 in Dart and 10 in Rust, and the `origin` axis of 163 variants in Go, 41 in Dart and 7 in Rust; Go has 12 of the `callback` ones and Dart 8, SPEC §11), `perf/` (the scale programs), `combos/` and `programs/` (the holdouts for checking a tool's fixes are `sheet` and `exchange`), `codegen/` (code made by the language's own generators and macros: `go generate`, Dart `part` files, `macro_rules!` and derives, 66 cells, SPEC §12), `stdlib/` (std functions, see SPEC §10), and `truth/<lang>/_meta.json` (the toolchain the truth was taken with). What a row means, how rows are keyed and how to read the difference between two versions: [docs/SPEC.md](docs/SPEC.md).

The coverage table is published after each merge to main: <https://yagihash.github.io/rivus-bench/>.
