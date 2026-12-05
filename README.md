# rivus-bench

A benchmark with ground truth for static analysis tools of Go, Dart and Rust. The fixtures and the truth are generated and taken by running
them; see [docs/DESIGN.md](docs/DESIGN.md).

**Go**

| all | statements | expressions | declarations | types | traps |
|---|---|---|---|---|---|
| [![go](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo.json)](https://yagihash.github.io/rivus-bench/) | [![go-statements](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-statements.json)](https://yagihash.github.io/rivus-bench/) | [![go-expressions](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-expressions.json)](https://yagihash.github.io/rivus-bench/) | [![go-declarations](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-declarations.json)](https://yagihash.github.io/rivus-bench/) | [![go-types](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-types.json)](https://yagihash.github.io/rivus-bench/) | [![go-traps](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fgo-traps.json)](https://yagihash.github.io/rivus-bench/) |

**Dart**

| all | statements | expressions | declarations | patterns | types | async | traps |
|---|---|---|---|---|---|---|---|
| [![dart](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart.json)](https://yagihash.github.io/rivus-bench/) | [![dart-statements](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-statements.json)](https://yagihash.github.io/rivus-bench/) | [![dart-expressions](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-expressions.json)](https://yagihash.github.io/rivus-bench/) | [![dart-declarations](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-declarations.json)](https://yagihash.github.io/rivus-bench/) | [![dart-patterns](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-patterns.json)](https://yagihash.github.io/rivus-bench/) | [![dart-types](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-types.json)](https://yagihash.github.io/rivus-bench/) | [![dart-async](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-async.json)](https://yagihash.github.io/rivus-bench/) | [![dart-traps](https://img.shields.io/endpoint?url=https%3A%2F%2Fyagihash.github.io%2Frivus-bench%2Fbadges%2Fdart-traps.json)](https://yagihash.github.io/rivus-bench/) |

The coverage table is published after each merge to main: <https://yagihash.github.io/rivus-bench/> (`COVERAGE.md` is not committed).

**CI.** The commands CI runs are in `scripts/ci/` (`go.sh`, `dart.sh`, `rust.sh`); run one locally with the toolchain installed (it needs `RUNNER_TEMP` set). `.github/workflows/ci.yml` only has triggers, permissions, toolchain setup and actions, so changing what CI checks means changing `scripts/ci/`, not the workflow.
