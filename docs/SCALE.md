# Measuring a tool with the scale generators

The scale generators make a program of a chosen shape and size N, with the truth of its value flow. What they make and the format of the truth are in [DESIGN.md §7.1](DESIGN.md). This page is how to use them. The benchmark does not run your tool and has no tool-specific code.

## 1. Generate one program

```
go run ./harness/cmd/harness gen-scale -lang go -shape scc -n 4000 -out $TMPDIR/scc-4000
```

- `-lang`: `go`, `dart` or `rust`. `-shape`: `chain`, `scc`, `callsites`, `nest`, `dispatch` or `closure`.
- `-n`: from 3 to 100000 (a Rust `nest` is capped at 2500; the error says so).
- `-out`: an empty directory (or one an earlier `gen-scale` wrote).
- `-type int|string|both` (default both) picks the lanes; `-per-file U` (default 250) the units per file.
- Run it from the repository root (it reads `truth/<lang>/_meta.json` for the toolchain line; `-root` changes where).

The directory is valid code. Build it to check it (Go `go build ./...`; Dart `dart compile kernel main`-style as in `docs/DESIGN.md`, or just point your tool at it; Rust `cargo build`). It holds `flow.jsonl` (the truth) and `meta.json` (`counts`: files, lines, functions, types, sources, sinks and rows, to plot a measurement against).

Large programs are input for a static analysis, not for running; a large N is not run by CI. To confirm that a directory of a size you generated builds and has the truth it claims (N small enough to run), use `go run ./harness/cmd/harness check-scale -dir <dir>`.

## 2. Sweep N

Generate a program per size and per shape, and measure your tool on each:

```
for n in 250 500 1000 2000 4000; do
  go run ./harness/cmd/harness gen-scale -lang go -shape chain -n $n -out $TMPDIR/chain-$n
done
```

## 3. Sweep P (many packages)

`-pkgs P` splits `chain` (a line of packages) or `dispatch` (a star of packages around one interface) into P packages, independent of N. To see what packages cost, hold N and sweep P; the units are the same, only their places change:

```
for p in 1 10 100 1000; do
  go run ./harness/cmd/harness gen-scale -lang go -shape dispatch -n 4000 -pkgs $p -out $TMPDIR/dispatch-4000-p$p
done
```

A growth of the tool's time or memory with P (or a fall in recall) is then caused by the packages. A sweep of N with P fixed, or both together (for example N = 40 x P), separates the two. P is at most N; `scc` and the other shapes refuse `-pkgs`.

## 4. Run your tool

Point it at the directory as you point it at any project, and tell it the names: sources are calls of `source` and `sourceString` (Rust `source_string`; in the Go packages form `bench.Source`, `bench.SourceString`), sinks are calls of `sink` and `sinkString` (Rust `sink_string`; Go packages `bench.Sink`, `bench.SinkString`). Measure time and memory with what you use (`/usr/bin/time -v`, the tool's report).

## 5. Score it

Turn the findings into `(source position, sink position)` pairs, as `file:line:col` of the `source(` and `sink(` tokens, the way `flow.jsonl` has them (in the packages form, files are `p0/u0000.go` and so on). The positive rows are complete, so:

- **recall** = positive rows found / positive rows;
- **false positives** = pairs reported that are not a positive row.

Both per lane (`type`), per shape and per size. "Does the tool lose flows as N grows" is recall(N) against N; "does its work grow faster than the program" is time(N) and memory(N) against `counts` in `meta.json`. A tool that merges the callee of `callsites`, `dispatch` or `closure` reports N-squared pairs, which are not in the truth. Control rows are samples of non-flows, not a list of them. Scoring scripts are the user's.

## 6. The committed copies

`perf/<lang>/<shape>/n3` and `n12`, and `perf/<lang>/{chain,dispatch}/n12-p3`, are small programs to read. CI regenerates them and fails on any difference, and runs `check-scale` on them.
