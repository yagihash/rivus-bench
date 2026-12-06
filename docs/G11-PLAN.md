# G11 plan: scale generators (programs of a chosen shape and size N)

Status: a plan, docs only. No template, fixture, truth or harness change. It describes what G11 builds (goals.md §3, condition 0), decides the open design points, and splits the work into tasks. The operator reads and approves it, then queues the tasks of section 8.

Sources, as read when this was written:

- DESIGN.md §3 (the truth format, `*.flow.jsonl`), §4 and §4.3 (the meaning tables, the value-flow check, string variants), §6 (CI), §7 "Performance benchmarks" (the one paragraph that anticipates G11), G9 and G10 check sections.
- `docs/G10-PLAN.md` (the shape of this document), `docs/CI-TIME.md` (measured CI times).
- `harness/rt/{go,dart,rust}` (the source/sink runtimes), `scripts/ci/*.sh`, the committed fixtures and truth.
- **goals.md and follow-ups.md are not in the repository.** The shapes of section 1 are my choice, built (before the review of PR #406 gave goals.md §3 condition 1) from the four that DESIGN.md §7 names (`N` mutually recursive functions, depth `N` of nested structs, `N` interface implementations, `N` closures passed to one helper) plus two that a measurement of "work grows with N" needs (a long call chain and one helper with `N` call sites). If goals.md lists other shapes, section 1 is the part to change; the rest does not depend on which six they are. Follow-up #356 / follow-ups.md 572 is read as the task text states it (section 5). Open questions are in section 9.

## 0. Summary of the decisions

| point | decision |
|---|---|
| shapes | the six of goals.md §3 condition 1 (`scc`, `chain`, `closure`, `dispatch`, `nest`, and **many packages/modules**, the last as `-pkgs P` on `chain` and `dispatch`) plus `callsites`; all exist in Go, Dart and Rust (none is left out) |
| value type | every program has an **int lane** and a **string lane** (`-type both`, the default): the same structure twice, side by side, each with its own sources and sinks |
| generator | new package `harness/scale` (Go stdlib only), commands `harness gen-scale` and `harness check-scale`; output is a set of named sources plus `flow.jsonl` and `meta.json` |
| truth | `*.flow.jsonl` as it is (fields `type`, `sink_type` and the rest unchanged); derived from the generator's construction, then checked by running the program at small N |
| committed | `perf/<lang>/<shape>/n3/` and `perf/<lang>/<shape>/n12/` (36 programs); large N is never committed |
| CI | regenerate and `git diff --exit-code perf/`; build and run the committed programs; about +10 to +25 s per job, `fresh_process` is not used |
| shared helper | **yes**, a small per-language, per-lane snippet table (`Lane`), not a template macro language (section 5) |
| tasks | 20 tasks: 2 common (core, truth), 3 language bases (each also renders `callsites`), 9 per-language shape tasks (A, B, C), 3 per-language `-pkgs` tasks (**required**), and the smoke build, docs and closing check (section 8) |

## 1. Shapes

### 1.1 What every shape has in common

**One program, many source/sink pairs.** A program has several *sources* (calls `source(k)`, one per source id `k`) and several *sinks* (calls `sink(j, v)`, one per sink id `j`). A run selects at most one source id and gives it a value; every other `source(k)` returns a constant of its own. Because the program has no state apart from that selection, one process can run all passes in sequence. This is the value-flow check of DESIGN.md §4 with ids added, so that a program with N pairs is one program and one run per source value, not N fixtures.

**Lanes.** The int lane uses `source(k)`/`sink(j, v)` with `int` (Rust `i64`) values; the string lane uses `sourceString(k)`/`sinkString(j, v)` with strings (DESIGN.md §4.3: `"src"` plus the decimal of the pass value). A lane is a copy of the shape with its own functions, types and ids (identifiers of the string lane have the prefix `s_`), so the two lanes never share a callee and cannot hide each other's flows. Where a step does arithmetic in the int lane (`x + c`), the string lane concatenates (`x + "c"`), which is the string meaning of the same syntax (both operands flow). A step that only passes a value (a parameter, a return) is the same in both lanes. Steps with a growing result (concatenation) appear once per path, never once per hop, so a string is never longer than a few characters more than its source. `-type int` and `-type string` generate one lane.

**Units, files, packages.** A *unit* is the thing that grows with N (a function, or a type with its methods). The generator writes units into files of at most `-per-file U` units (default 250), named `u0000.<ext>`, `u0001.<ext>`, ... (fixed width, so the sort order is the numeric one). By default one package (Go), one set of libraries with relative imports (Dart) or one crate whose files are `mod`s (Rust) holds them all. **`-pkgs P` is required, not optional: it is the sixth shape of goals.md §3 condition 1 (section 1.10).** It puts the units into `P` packages/libraries/modules, generated and local (no third-party code, no network), and P is a size of its own, independent of N. `scc` refuses `-pkgs > 1` because a cycle across Go packages is not legal, and the three languages keep one rule. Besides the unit files every program has `bench.<ext>` (the support code, the same text for every shape, section 2.4), `run.<ext>` (the functions `run_int` and `run_string` that call the entry units) and the language's build file.

**Truth of a shape: its meaning table.** What a shape writes is short, like a meaning table (DESIGN.md §4): for each source id, which sink ids it reaches and how. The generator makes the rows from the same loop that makes the code (section 3), and the run check (section 4.3) confirms them at small N.

- **Positive rows**: every `(source, sink)` pair where changing only the source's value changes the sink. The list is **complete**: every pair that is not listed does not flow (`meta.json` says `"complete": true`), so a user counts false positives against the positives alone.
- **Control rows**: one per sink, the first source after the sink's lowest reaching source, in cyclic id order, that does not reach it. They are samples (the format of the fixtures has controls, and a reader sees one), not a list of all non-flows.
- **Implicit rows** (`implicit: true`) are written where the shape has a condition on a source (only `chain`; the other shapes have conditions only on constants, so there is nothing implicit in them: stated in each shape).

**Sizes.** "per lane" below; `-type both` doubles every count except files and the support code.

### 1.2 The shapes, and what N scales

| shape | what grows | functions | types | sources | sinks | rows (positive + control) |
|---|---|---:|---:|---:|---:|---:|
| `chain` | call depth | N | 0 | 2 | N+2 | (N+2)+(N+2) |
| `scc` | size of one strongly connected component | N | 0 | 2 | N+1 | (N+1)+(N+1) |
| `callsites` | call sites of one helper | N+1 | 0 | N | N | N+N |
| `nest` | access-path depth of a nested value | 2 | N+1 | N+1 | N+1 | (N+1)+(N+1) |
| `dispatch` | implementations of one interface | N (+N methods) | N+1 | N | N | N+N |
| `closure` | closures passed to one helper | N+1 (+N closures) | 0 | N | N | N+N |

The packages form (`chain` and `dispatch` with `-pkgs P`, section 1.10) is the seventh row of this table in effect: its counts are those of the shape it splits, plus P packages and P-1 (line) or P (star) cross-package import edges.

What each stresses, in the words a user needs: `chain` is interprocedural depth and summary length; `scc` is a fixpoint over a cycle of N functions (and confusion of two parameters); `callsites` is context sensitivity (one helper, N callers, N-squared false flows if the helper is merged); `nest` is access-path length and field depth; `dispatch` is call-graph construction with N targets of one interface (N-squared edges if all call sites see all targets); `closure` is higher-order flow through one helper with N distinct captured variables.

Sketches follow for N = 3, int lane (the string lane is the same with the types of §1.1). Go is shown in full; Dart and Rust show the lines that differ. `source`, `sink` come from `bench.<ext>`. Source and sink ids are in the comments.

### 1.3 `chain`: a call chain of depth N

Functions `c0 ... c(N-1)` call each other in a line; each records the first parameter, the last one also records the second parameter and makes one implicit flow. Two sources: `0` (the value that travels) and `1` (a second parameter that travels too).

Truth: source 0 reaches sinks `0 .. N-1` (explicit, one per hop) and sink `N+1` (implicit: a branch on it); source 1 reaches sink `N`. Controls: sinks `0 .. N-1` and `N+1` take source 1; sink `N` takes source 0. The implicit flow is why both lanes have a condition on the source: `x >= 0` in the int lane (the source values lie on both sides of 0, DESIGN.md §4), `len(x) > 5` in the string lane (`"src6"` has length 4, `"src-37"` has 6, so the branch changes with the value).

```go
// u0000.go
func c0(x, y int) { sink(0, x); c1(x, y) }          // sink 0
func c1(x, y int) { sink(1, x); c2(x, y) }          // sink 1
func c2(x, y int) {
	sink(2, x)                                       // sink 2
	sink(3, y)                                       // sink N = 3, reached by source 1
	z := 2
	if x >= 0 { z = 1 }
	sink(4, z)                                       // sink N+1 = 4, implicit from source 0
}
// run.go
func run_int() { c0(source(0), source(1)) }
```

Dart: `void c0(int x, int y) { sink(0, x); c1(x, y); }`, last: `final z = x >= 0 ? 1 : 2;`. Rust: `pub fn c0(x: i64, y: i64) { sink(0, x); crate::u0000::c1(x, y); }`, last: `let z = if x >= 0 { 1 } else { 2 };`. String lane Rust takes `&str` (`sink_string(x)` accepts it, DESIGN.md §4.3) and writes `if x.len() > 5 { "a" } else { "b" }`.

### 1.4 `scc`: N mutually recursive functions

`r0 ... r(N-1)` form one ring: `r_i` calls `r_(i+1 mod N)`. The hop budget `n` is a constant (`N`), so one run goes once around the ring and visits `r0` a second time, which makes the back edge `r(N-1) -> r0` run. Source 0 is `x`; source 1 is `y`, passed along the whole ring and never used, which a tool that merges the two parameters of a recursive function reports as a flow.

Truth: source 0 reaches sinks `0 .. N-1` (the record at each function) and sink `N` (the value returned through the whole recursion); source 1 reaches nothing. Controls: source 1 for every sink. No implicit flow: every condition of the shape is on the constant hop budget, so a branch on a source does not exist here.

```go
func r0(x, y, n int) int { sink(0, x); if n > 0 { return r1(x, y, n-1) }; return x }
func r1(x, y, n int) int { sink(1, x); if n > 0 { return r2(x, y, n-1) }; return x }
func r2(x, y, n int) int { sink(2, x); if n > 0 { return r0(x, y, n-1) }; return x }
func run_int() { sink(3, r0(source(0), source(1), 3)) }       // sink N = 3
```

Dart `int r0(int x, int y, int n) { sink(0, x); if (n > 0) return r1(x, y, n - 1); return x; }`. Rust `pub fn r0(x: i64, y: i64, n: i64) -> i64 { sink(0, x); if n > 0 { return r1(x, y, n - 1); } x }`; a cycle between Rust modules (files) is legal, between Go packages not (see `-pkgs`). When the program is run at a large N the recursion is N deep: Rust runs it in a thread with a large stack (section 2.4); Go grows the stack; a Dart run may need `--old-gen-heap-size` left alone and N under about 10000.

### 1.5 `callsites`: one helper with N call sites

One helper returns its argument; N functions each call it with their own source and sink the result.

Truth: source `i` reaches sink `i` only. Controls: source `(i+1) mod N` for sink `i`. A tool that merges the helper's calls reports every `(j, i)`, N^2 pairs, as flows; they are not in the truth, which is complete. No implicit flow: no condition.

```go
func id(x int) int { return x }                      // the one helper
func u0() { sink(0, id(source(0))) }
func u1() { sink(1, id(source(1))) }
func u2() { sink(2, id(source(2))) }
func run_int() { u0(); u1(); u2() }
```

Dart `int id(int x) => x;`, `void u0() { sink(0, id(source(0))); }`. Rust `pub fn id(x: i64) -> i64 { x }`. The string lane's helper is `s_id`; to make the string meaning appear, `s_u_i` sinks `s_id(sourceString(i))`, nothing more (the flow is a pure copy; concatenation is in `dispatch` and `closure`).

### 1.6 `nest`: a value nested N levels deep

Types `T0 ... TN`; `T_i` holds a reference to a `T_(i-1)` (`inner`) and an own int field `v`. `build` creates the whole object from the inside out, with source `i` stored in level `i`'s `v`; `read` goes down one level at a time through locals and sinks level `j`'s `v` with sink `j`. The access path to the deepest value is N long, and no single expression is: that keeps the source parseable at N = 4000.

Truth: source `i` reaches sink `i`. Controls: source `(i+1) mod (N+1)` for sink `i`. A tool that limits the access path length, or does not keep fields apart, confuses levels. No implicit flow.

```go
type T0 struct{ v int }
type T1 struct{ inner *T0; v int }
type T2 struct{ inner *T1; v int }
type T3 struct{ inner *T2; v int }
func build() *T3 {
	t0 := &T0{v: source(0)}
	t1 := &T1{inner: t0, v: source(1)}
	t2 := &T2{inner: t1, v: source(2)}
	return &T3{inner: t2, v: source(3)}
}
func read(t3 *T3) {
	d2 := t3.inner; d1 := d2.inner; d0 := d1.inner
	sink(3, t3.v); sink(2, d2.v); sink(1, d1.v); sink(0, d0.v)
}
func run_int() { read(build()) }
```

Dart `class T1 { T0 inner; int v; T1(this.inner, this.v); }`. Rust `pub struct T1 { pub inner: Box<T0>, pub v: i64 }`, `let t1 = T1 { inner: Box::new(t0), v: source(1) };`, down: `let d2: &T2 = &t3.inner; let d1: &T1 = &d2.inner;`. **Risk (Rust):** rustc evaluates drop glue and auto traits through all nested types and has a recursion limit (128 by default); `nest` may stop building at a depth the limit allows. The Rust `nest` task measures the largest N that builds, emits `#![recursion_limit = "..."]` if it helps, and records the result (a `max_n` the plan did not know) in the PR; if it cannot, the shape's Rust size is capped and the cap is written in `meta.json` and in the docs. The runtime has no state of its own, so a deep `Box` chain is only dropped at the end of the process.

**Measured (Rust, rustc 1.100.0, G11-RUST-C):** drop check overflows at the default limit of 128 (`overflow while adding drop-check rules`, N = 200), so a Rust `nest` program starts with `#![recursion_limit = "N+128"]`, which is enough up to N = 10000 with plain `rustc -C opt-level=0`. With the flags of `take-truth` and `check-scale` (`-C debuginfo=1`) rustc dies with a stack overflow in debuginfo from N = 3000 (N = 2750 builds and runs). So the Rust `nest` size is capped at **N = 2500** (`RustNestMaxN`): `gen-scale` refuses a larger N and `meta.json` of a Rust `nest` program has `"max_n": 2500`.

### 1.7 `dispatch`: N implementations of one interface

An interface `Op` has one method `apply`; N types implement it, each with an own constant field `c`; N functions each build one concrete value as an `Op` and call `apply` through the interface with their own source.

Truth: source `i` reaches sink `i` through `apply` of implementation `i`. Controls: source `(i+1) mod N`. A tool that resolves an interface call to all N implementations (class hierarchy analysis) reports N^2 flows; they are not in the truth. The method's step is `x + c` (int) or `x + c` string concatenation (string lane), so the string meaning of `+` is there, once per path. No implicit flow; the dynamic dispatch is an implicit *call*, which is what the shape is about.

```go
type Op interface{ apply(x int) int }
type A0 struct{ c int }; func (a A0) apply(x int) int { return x + a.c }
type A1 struct{ c int }; func (a A1) apply(x int) int { return x + a.c }
type A2 struct{ c int }; func (a A2) apply(x int) int { return x + a.c }
func u0() { var o Op = A0{c: 10}; sink(0, o.apply(source(0))) }
func u1() { var o Op = A1{c: 11}; sink(1, o.apply(source(1))) }
func u2() { var o Op = A2{c: 12}; sink(2, o.apply(source(2))) }
```

Dart `abstract class Op { int apply(int x); }`, `class A0 implements Op { final int c; A0(this.c); int apply(int x) => x + c; }`. Rust `pub trait Op { fn apply(&self, x: i64) -> i64; }`, `impl Op for A0 { fn apply(&self, x: i64) -> i64 { x + self.c } }`, call site `let o: &dyn Op = &A0 { c: 10 }; sink(0, o.apply(source(0)));` (a trait object, so one `Op` and N impls, not N monomorphized copies). The interface sits in the first unit file; the implementations are spread over the files like any unit.

### 1.8 `closure`: N closures passed to one helper

One helper `apply(f, x)` calls `f(x)`. N functions each capture their own source in a local, make a closure that adds it to its argument and pass the closure to the helper.

Truth: source `i` reaches sink `i` through the capture. Controls: source `(i+1) mod N`. A tool that merges the helper's `f` parameter over all callers reports N^2 pairs. The closure's step is `x + k` (int) or string concatenation (string lane). No implicit flow; the closure call is the implicit call.

```go
func apply(f func(int) int, x int) int { return f(x) }
func u0() { k := source(0); f := func(x int) int { return x + k }; sink(0, apply(f, 1)) }
func u1() { k := source(1); f := func(x int) int { return x + k }; sink(1, apply(f, 1)) }
func u2() { k := source(2); f := func(x int) int { return x + k }; sink(2, apply(f, 1)) }
```

Dart `int apply(int Function(int) f, int x) => f(x);`, `void u0() { final k = source(0); sink(0, apply((int x) => x + k, 1)); }`. Rust `pub fn apply(f: &dyn Fn(i64) -> i64, x: i64) -> i64 { f(x) }`, `let k = source(0); sink(0, apply(&move |x| x + k, 1));` (`&dyn Fn`, one instance of `apply`).

### 1.10 Many packages/modules: `-pkgs P` on `chain` and `dispatch`

goals.md §3 condition 1 asks for a form that is split into many packages/modules. It is `-pkgs P` on two shapes, one for each import graph a tool meets: a **line** and a **star**. The unit code and the rows are those of `chain` and `dispatch` (sections 1.3 and 1.7); only where the units live changes. Everything is generated and local: no third-party import, and the support code `bench` is a package of its own that every other one imports.

| form | packages | import graph | N grows | P grows | truth |
|---|---|---|---|---|---|
| `chain -pkgs P` | `p0 ... p(P-1)`, each with about N/P of the chain's functions; the last function of `p_k` calls the first of `p_(k+1)` | a line of P packages (`p_k` imports `p_(k+1)`), import depth P | the functions per package and the call depth | the number of packages, the import depth, the cross-package edges (P-1) | the rows of `chain` at N: the packages do not change the relation, only the places of the tokens (`file` in a row is `p3/u0000.go`) |
| `dispatch -pkgs P` | `api` holds the interface; `p0 ... p(P-1)` hold about N/P implementations each; `main` (the entry package) imports all of them | a star: P implementation packages each importing `api`, the entry importing the P packages | the implementations in total | the packages, the fan-in of the entry, the cross-package targets of one interface | the rows of `dispatch` at N |

N and P are independent: `-n 4000 -pkgs 1` and `-n 4000 -pkgs 400` are the same program split differently, so a user measures what the packages cost (the work of a tool that handles one package at a time, the cost of imports) apart from what the units cost. P is at least 1 and at most N; 1 is the default and the form of the six shapes above. Per language:

- **Go:** one directory per package, `p0/`, `p1/`, ..., imported as `scalebench/p1` (the module of `go.mod`); functions are exported (`C0`) because they cross packages; `api` and `bench` are packages too. The line imports in one direction, so there is no cycle.
- **Dart:** one directory per library group with relative imports (`import '../p1/u0000.dart';`); no `pubspec.yaml`.
- **Rust:** one `mod p0;` per group with `p0/mod.rs` and `pub mod`, called as `crate::p1::c0(..)`; one crate, so the modules are the unit of visibility (the packages of Rust's crates would need a workspace, which is not needed for this and would make the build slower).

Sketch, Go, `chain -pkgs 3` at N = 3 (one function per package; int lane):

```go
// p0/u0000.go
package p0
import ("scalebench/bench"; "scalebench/p1")
func C0(x, y int) { bench.Sink(0, x); p1.C1(x, y) }
// p1/u0000.go: package p1, C1 records sink 1 and calls p2.C2
// p2/u0000.go: package p2, C2 records sinks 2, 3 and 4 (the end of the chain, as in 1.3)
```

(The support functions are `bench.Source` and `bench.Sink` there: a package name qualifies them; `bench.<ext>` keeps the names `source`/`sink` in the single-package forms, and the usage section says a user maps the names `source`/`Source` and so on.)

### 1.9 What is left out

No shape is left out for a language: each of the shapes above is expressible in Go, Dart and Rust. What a language cannot do is called out where it matters (Go: a cycle across packages, so `scc` has no `-pkgs`; Rust: the recursion limit of `nest`; Dart: stack depth of a run at large N). Shapes that need a thing the languages do not share (Go channels, Dart isolates, Rust threads, generics, async) are not in G11: they are concurrency or type-system stress, not size stress, and their order is not deterministic (DESIGN.md §8.7).

## 2. The generator

### 2.1 Where it lives

`harness/scale/` (package `scale`), Go standard library only, no new dependency, no rivus code.

| file | content |
|---|---|
| `scale.go` | the types: `Program{Sources []Source; Flows []Flow; Meta Meta}`, `Source{Name string; Text []byte}`; the options; `Generate(lang, shape, n, opts) (Program, error)`; the writer of `flow.jsonl` and `meta.json`; the checks that every output is a function of the options only |
| `writer.go` | a line builder that tracks the line and column of what it writes, so the generator knows the position of every `source(` and `sink(` token as it writes it |
| `shapes.go` | the shape tables (six shapes; the packages form changes only where units live): for a size N and a lane, the units and the rows (language-neutral, section 3) |
| `lane.go` | the snippet table of section 5 |
| `go.go`, `dart.go`, `rust.go` | the renderers of a language: units to text, the support file, the build file, the build and run commands |
| `check.go` | `CheckScale`: builds, runs, compares (section 4.3) |

`harness/cmd/harness/main.go` gets two commands. **`harness/scale` imports `harness/truth` (for `FlowSources` and the toolchain line of `truth/<lang>/_meta.json`); `harness/truth` must never import it.** The Rust shared input hash covers the Go files of `harness/truth` and what it imports (DESIGN.md §6), so a change to the scale generator must not retake every Rust fixture.

### 2.2 The CLI

```
harness gen-scale -lang go|dart|rust -shape chain|scc|callsites|nest|dispatch|closure -n 4000 -out <dir>
                  [-type int|string|both]   (default both)
                  [-per-file 250]           (units per file)
                  [-pkgs 1]                 (packages/libraries/modules, section 1.10; chain and dispatch)
                  [-root .]                 (where truth/<lang>/_meta.json is read)
harness gen-scale -committed -lang go       writes (or rewrites) every perf/<lang>/ program of section 4
harness check-scale -lang go [-only globs]  builds and runs the committed programs and checks their truth (section 4.3)
harness check-scale -lang go -dir <dir>     the same for one generated directory (for a user's N, if they want it)
```

`-out` must be an empty directory or one `gen-scale` made earlier (it refuses to write into a directory that holds anything it does not recognise by the `meta.json` it wrote). `-n` is at least 3 and at most 100000. The generator reads no clock, no environment and no random source.

### 2.3 The output

A set of named sources, as DESIGN.md §7 asks: `Program.Sources`, sorted by name; written as files of the same names. For `go chain n12 -per-file 5`:

```
perf/go/chain/n12/
  bench.go  run.go  u0000.go  u0001.go  u0002.go  go.mod
  flow.jsonl   meta.json
```

Dart has no build file (relative imports; the files are `bench.dart`, `run.dart`, `u0000.dart`, ...); Rust has `Cargo.toml` (edition 2024, the profile of the fixtures) and `main.rs` with the `mod` lines, the unit files beside it. **Deterministic to the byte**: no map is ranged over (every table is a slice), fixed-width file names, `\n` line ends, tabs in Go, two spaces in Dart and four in Rust as the formatters of the languages do, no timestamp, no path. A test generates every program twice and compares, and a test per language checks that the generated text is already in the language's canonical form (`go/format`; Dart and Rust have no stdlib formatter in the harness, so their text is checked by the same builder rules instead).

`flow.jsonl` and `meta.json` are the truth (section 3). The two files are part of the output set, so a user who generates a directory has the truth next to the sources.

### 2.4 How each language's program is built and run

The support file `bench.<ext>` has the same text for all shapes of a language (about 40 lines). It holds the selection state (the selected lane, source id and value), `source(k)` (the pass value if `k` is selected, else a constant of `k`), `sourceString(k)`, `sink(j, v)` and `sinkString(j, v)` (record `v` under `j`), and the entry point. It uses no `harness/rt` code and no probes: the user's tool sees plain functions named `source`, `sourceString`, `sink`, `sinkString` and nothing the benchmark needs to run the check.

The entry point has two modes. With no argument it runs `run_int` and `run_string` once with nothing selected and exits 0 (a program that builds and runs). With `-flows -1,6,-37,1000` (the source values of `truth/<lang>/_meta.json`) it runs every pass in one process: for each lane and each source id, and each value, it resets the sinks, selects the source, calls `run_int` or `run_string`, and prints one JSON document with the sink values of each pass (sinks never reached are `null`). One process for all passes is possible because no unit has state; so **no `fresh_process` is used anywhere in G11**.

| language | build | run |
|---|---|---|
| Go | `go build -o <tmp>/bin ./` in the output directory (`go.mod`: module `scalebench`, the `go` line of the repository) | `<bin>` or `<bin> -flows ...` |
| Dart | `dart compile kernel -o <tmp>/x.dill main` (`run.dart` imports the units; `bench.dart` has `main`), as `take-truth` does | `dart run --enable-asserts <dill>` or with `-flows`; asserts do not matter, no unit asserts |
| Rust | `rustc --edition 2024 -C debuginfo=1 -o <tmp>/bin main.rs` (the way `take-truth` builds a fixture with no dependency); `Cargo.toml` is there for a user's `cargo build` | `main` runs `run_*` in a thread of 256 MiB stack, so that `scc` and the drop of `nest` do not overflow at a moderate N |

A large N is **not** run by CI and need not be run by the user: the program is input for a static analysis. It must build, which is what the smoke step of section 6 checks.

## 3. The truth format

**Reuse `*.flow.jsonl` as it is.** One file per program, `flow.jsonl`, with the fields of DESIGN.md §3 and no new field:

(Positions below are illustrative.)

```json
{"fixture":"chain-n3","flow":true,"func":"c1","id":"int-0-1","implicit":false,"sink":"u0000.go:2:25","source":"run.go:2:27","type":"int"}
{"fixture":"chain-n3","flow":false,"func":"c1","id":"int-1-1","implicit":false,"sink":"u0000.go:2:25","source":"run.go:2:41","type":"int"}
```

- `fixture` is `<shape>-n<N>`; `func` is the function (or method) that holds the sink call; `id` is `<lane>-<source id>-<sink id>`, unique in the file; `source` and `sink` are `file:line:col` of the `source(`/`sink(` token in the generated file (position of the file in the directory, no path), as in the fixtures; `type` is `"int"` or `"string"` (the lane); `implicit` and `flow` as in the format. `sink_type` is not used by G11 (a lane's source and sink have the same type), the format allows it.
- Lines are sorted by `(type, source id, sink id, flow)`, keys sorted, no whitespace, as DESIGN.md §3 says.
- No `truth/` file is touched, and `take-truth`, `TestMetaKeysInDesign` and `CheckFlowRows` (which read `truth/<lang>/*.flow.jsonl`) do not look at `perf/`. A new test, `CheckFlowRows`-like, checks `perf/**/flow.jsonl` (types, id uniqueness, the position points at a `source(`/`sink(` token of that file).

**`meta.json`** (sorted keys, compact): `schema`, `lang`, `lang_version`, `toolchain` (both copied from `truth/<lang>/_meta.json` of `-root`, so the toolchain is recorded without the generator running one), `shape`, `n`, `types` (the lanes), `per_file`, `flow_sources`, `complete` (`true`), and `counts` (`files`, `lines`, `functions`, `types`, `sources`, `sinks`, `rows`: what a user plots a measurement against). `check-scale` fails when `toolchain` is not the one that is running.

**How the truth is derived, without a hand-written line.** The truth is not written beside the code, it is made by the same code that writes the program: a shape is a Go function that, for N and a lane, yields units and, for each unit, the source call and sink call it contains with their ids and the reach (`chain`: unit `i` records the first parameter, so `reach(0 -> i)`). The writer returns the position of each token it writes, the row is made from the positions and the reach, and nobody types a line number. What is hand-written is the shape table: per shape, the lines of section 1 (a few lines each: "source 0 reaches the record of every hop"). That is the "short meaning table" of the project rules: reviewable in a sitting. The run check (section 4.3) is what guards it against a wrong table.

## 4. Committed small sizes

### 4.1 Which N, and where

| path | N | `-per-file` | why |
|---|---:|---:|---|
| `perf/<lang>/<shape>/n3/` | 3 | 250 (default) | the size of the sketches above; one unit file; small enough to read in a review |
| `perf/<lang>/<shape>/n12/` | 12 | 5 | N crosses a digit boundary (ids `9` to `10`, `-1` of the cyclic wrap), and three unit files make cross-file calls, imports and `mod`s appear |
| `perf/<lang>/chain/n12-p3/`, `perf/<lang>/dispatch/n12-p3/` | 12 | 5 | the packages form (section 1.10): P = 3 packages of 4 units each, import line and star |

6 shapes x 3 languages x 2 sizes = 36 programs, plus 2 packages programs per language = 42; at about 40 to 90 lines for N = 3 and about 120 to 250 for N = 12 per program and lane, 5,000 to 8,000 lines in all (generated files, not counted in a pull request's code lines). The list is a Go table, `scale.Committed`, so a size is added in a reviewed code change. **Large N is never committed**: it is generated on demand.

### 4.2 How CI keeps them

`scripts/ci/<lang>.sh` (not `.github/workflows/`, so no approval is needed, DESIGN.md §6) gets two parts, after "Check the fixtures":

```bash
group "Check the scale programs"
go run ./harness/cmd/harness gen-scale -committed -lang go
git add -N perf/
git diff --exit-code perf/

group "Check the scale truth by running"
go run ./harness/cmd/harness check-scale -lang go
```

The first is the generated-files-are-never-merged-by-hand rule applied to `perf/`: stale or hand-edited output shows as a diff. The second builds and runs. Two developers who change different shapes of a language touch different directories (`perf/go/scc/` and `perf/go/nest/`), so tasks of different shapes do not conflict in generated files; a change to the language's support file changes all of that language's 12 programs (in a stack: regenerate after merging the branch below, as the project rules say).

### 4.3 The execution check at the small N

`check-scale` builds each committed program (section 2.4) and runs it with `-flows`, once per source value of `flow_sources`, for every lane and source id. The rule is the one of DESIGN.md §4, applied to the whole program at once:

1. For a lane and a source id `k`, the set `changed(k)` is the sink ids whose recorded value differs between at least two of the source values (a sink never reached in a pass is `null` in it; `null` against a value is a difference).
2. `changed(k)` must equal the set of sinks of the **positive** rows of source `k`. A sink in `changed(k)` but not in the rows is a missing row (the list is complete); a positive row whose sink is not in `changed(k)` is a flow that cannot be observed. Both fail.
3. A control row's sink is never in `changed(k)` for the control's source: implied by 2 (the control row's sink would be a listed positive of `k` otherwise), and checked again on its own so that the message names the row.
4. A source id that no row has, and a sink id that no row has, fail (a source or sink the truth does not know about).

This is stronger than the fixtures' check (rows against a run) in one respect: because the whole relation at small N is enumerated, "the positives are complete" is checked, not assumed. At large N the same construction gives the rows, and the property that makes that sound is that every shape's reach is a function of the structure that grows only by repeating a unit: the same code at N = 3 and N = 12 (two sizes, with a digit boundary and several files) is the evidence for N = 4000. The G11 check task (section 8) also runs this check at a few more N that are not committed (for example 30 and 100) once, and records the result.

The check does not use decision sequences (`rt.D()`): the programs have no decisions, only the constant hop budget and the two conditions of `chain` that the source values decide. So the run is a single pass per value, a few milliseconds.

## 5. Shared-snippet helper (follow-up #356, follow-ups.md 572)

Follow-up 572 reads: "`{V}_view`/`_big`/`_text` helpers copied into 7 files; needs generator support for shared snippets". It is about the **fixture** generator: in the G10 string variants, the meaning tables (`templates/<lang>/meaning/`, expanded by `harness/gen` and checked by `harness/table`) copied the same helper declarations into 7 files. It is not about the scale generator. Two things are decided here, apart.

### 5a. The scale generator: a `Lane` table (yes, small)

G11 emits every program twice (an int lane, a string lane) in three languages. Without a shared piece, each of the shape-by-language renderers would have its own `if lane == string { "string" } else { "int" }` for the type name, the source and sink function names, the literal syntax, the combining step (`x + c`) and the zero value; that is the same kind of repetition. So `lane.go` has one table per language, `type Lane struct { Type, Source, Sink, Lit, Zero, Prefix string; Step func(x, c string) string; Cond func(x string) string }`, once for the int lane and once for the string lane of each language: 6 small values (about 12 lines each). A renderer asks the lane for names and for the two bodies that differ (`Step`, and `Cond` for the implicit flow of `chain`) and writes its structure once. It is not a macro or template language. It is code in `harness/scale`, tested by a table test that renders every lane of every language for `chain` and checks the names, and it needs nothing from the fixture generator. The shape tables (section 3) are language-neutral already.

### 5b. The fixture generator: not in G11; it goes to the G13 design

Should `harness/gen`/`harness/table` get a mechanism for shared snippets (a helper declared once and used by several meaning entries) in G11? **No.** It goes to the first design task of G13, together with the three follow-ups the user already put there: the type-switching placeholder `{PARSE}` (#357), per-type bodies (#374) and the capitalising placeholder (#374). Reasons:

- No G11 task needs it. The scale generator does not use the meaning tables, `harness/gen` or `harness/table` (section 2.1: `harness/scale` imports only the truth constants), and no task of section 8 edits a fixture, a template or a meaning entry.
- The four follow-ups are one design question (what a meaning entry can parameterise: a type, a name, a body, a shared declaration). Deciding one of them in G11 would fix part of the answer before G13 has looked at all four.
- A change to `harness/gen` or the tables changes the generated fixtures of all three languages and retakes them (and, for Rust, the shared input hash), which is a large, risky change with no benefit to G11.

I found no reason for it to be needed in G11. If the user knows one, it is a task to add to section 8 (a fixture-side task, run before the shape tasks, since nothing in them depends on it).

## 6. CI time

Today's CI is about 3 min 40 s (the longest job, Dart, about 172 s of it; DESIGN.md "G10 check", CI-TIME.md "The whole CI after the string variants"); the budget is 10 min. The estimates below are estimates, unmeasured, in the style of DESIGN.md §6; the G11 check task measures them.

**Per committed program (36 programs plus 6 packages programs, 14 per language):**

| step | Go | Dart | Rust |
|---|---|---|---|
| `gen-scale -committed` (all 12) | <0.5 s | <0.5 s | <0.5 s |
| build one program | ~0.5 s (`go build`, warm std cache; link dominates) | ~1.5 s (`dart compile kernel` on a small tree) | ~1 s (`rustc` debug, N = 12 over 3 modules) |
| run `-flows` (the whole check of a program) | ~10 ms | ~0.4 s (JIT start) | ~10 ms |
| 12 programs, one after the other | ~7 s | ~23 s | ~13 s |
| 12 programs, four at a time (what `check-scale` does, 4 vCPU) | ~3 s | ~8 s | ~5 s |

So the committed check adds **about 5 to 10 s per job** (and at most 25 s if it ran serially); the longest job (Dart) goes from about 172 s to about 180 s, the whole CI from about 3 min 40 s to about 3 min 50 s. The generation check is under a second. The Rust job in a pull request skips unchanged fixtures (DESIGN.md §6); the scale programs have no input hash and are always built (about 5 s), because they are cheap and a `perf/` diff must be seen on every pull request.

**Per shape (one program of N = 12; rough, Rust the longest):** `chain`, `scc`, `callsites`: the smallest (about 40 lines per lane); `dispatch`, `closure`: the most items per N (types, impls, closures; +20% build); `nest`: Rust may need the recursion limit and is the one to measure.

**The packages programs (section 1.10):** two per language, N = 12 over 3 packages; Go builds them with `go build ./...` (3 small packages, ~0.7 s each program), Dart ~1.5 s, Rust ~1 s: about +2 to +4 s per job. P is the one size the estimate does not know: a large P (hundreds of packages) is a smoke-build question, so the smoke (below) also builds `chain -pkgs 100` at N = 1000.

**`fresh_process`: not used** (no flow in these programs depends on state set once per process; the passes run in one process, section 2.4). Its cost, about 20 s per Dart row, is therefore zero.

**Smoke build at a large N (a task of section 8).** To catch a generator that is right at N = 12 and breaks at 4000 (a parser limit, a recursion limit), CI builds, without running, each shape at N = 1000, int lane only: estimated Go 6 x 1.5 s, Dart 6 x 2.5 s, Rust 6 x 3 to 5 s (`nest` unknown), so **about 10 to 30 s per job** if it is serial, less in parallel. The task measures it, and the rule is: under 45 s per job it stays in `scripts/ci/<lang>.sh`; over it moves to the scheduled workflow (`latest-stable.yml`'s slot, outside the 10-minute budget), and the pull request says so. The totals stay under 4.5 min on those estimates, well inside the budget; nothing here asks for a workflow change.

## 7. Usage: how a user measures their tool

1. Generate one program at a size: `harness gen-scale -lang go -shape scc -n 4000 -out /tmp/scc-4000` (a sweep is a loop over N, for example 250, 500, 1000, 2000, 4000, and over the shapes). The directory builds (`go build`; Dart: `dart compile kernel`; Rust: `cargo build`), which is a check that the program is valid code, and holds `flow.jsonl` and `meta.json` with the size counts.
1a. To measure what packages cost, add `-pkgs P` for `chain` and `dispatch` (section 1.10) and sweep P with N fixed (for example `-n 4000 -pkgs 1`, `10`, `100`, `1000`): the program is the same units split into more packages, so a growth of the tool's time or memory with P, or a drop in recall, is caused by the packages. A sweep of N with P fixed, or both together (N = 40 x P), separates the two.
2. Point the tool at the directory as it points it at any project, and tell it the names: the sources are the calls of `source` and `sourceString`, the sinks the calls of `sink` and `sinkString` (the same names in every shape and language; a tool's own configuration for them is the user's). Run it for each size; measure its time and its memory with whatever the user uses (`/usr/bin/time -v`, the tool's own report). The benchmark does not run the tool and has no tool-specific counting.
3. Turn the tool's findings into `(source position, sink position)` pairs in the format of `flow.jsonl` (`file:line:col` of the `source(` and `sink(` tokens). The truth is complete, so: **recall** at size N = positive rows found / positive rows; **false positives** = pairs reported that are not a positive row. Both are per type, per shape, per size; "does the tool lose flows as N grows" is recall(N) against N, and "does its work grow faster than the program" is time(N) and memory(N) against `counts` in `meta.json` (lines, functions, rows). Scoring scripts belong to the user, so no tool-specific format or parser is part of G11.
4. The committed `perf/<lang>/<shape>/n3` and `n12` are the reading copies of what the generator makes, and `harness check-scale -dir <dir>` confirms that a directory of any N a user generated builds and has the truth it claims (for N small enough to run).

## 8. Task list

One task = one change of about 200 code lines (tests, docs and generated files not counted); one pull request per task where tasks can run in parallel. A per-language base first, the shape tasks behind it, the three languages in parallel (rivus waits on Dart and Rust, so queue **Dart and Rust before Go** inside each level), the closing check last. Every task that adds programs or rows is `feat:` (the benchmark's data is its product); a task that only changes prose is `docs:`.

```
G11-CORE
  ├─ G11-TRUTH ──┬───────────────┬──────────────┐
  ├─ G11-DART ───┤                │              │
  ├─ G11-RUST ───┤  (base of a language + G11-TRUTH)
  └─ G11-GO ─────┘
        each base ── G11-<L>-A, G11-<L>-B, G11-<L>-C ── G11-<L>-PKGS
                                     all of them ── G11-SMOKE ── G11-DOC ── G11-CHECK
```

| task | title | depends on | size |
|---|---|---|---|
| G11-CORE | `feat(scale): the scale generator core and gen-scale/check-scale commands` | none | ~200 |
| G11-TRUTH | `feat(scale): the six shape tables and the truth rows` | CORE | ~200 |
| G11-DART | `feat(scale): the Dart base: support file, lane snippets, build and run, CI parts` | CORE | ~200 |
| G11-RUST | `feat(scale): the Rust base: ...` | CORE | ~200 (may need 2 pull requests, a stack) |
| G11-GO | `feat(scale): the Go base: ...` | CORE | ~150 |
| G11-DART-A / -B / -C | `feat(scale): Dart shapes chain+scc / callsites+dispatch / nest+closure` | DART, TRUTH | ~120 to 200 each |
| G11-RUST-A / -B / -C | the same for Rust | RUST, TRUTH | ~120 to 200 each |
| G11-GO-A / -B / -C | the same for Go | GO, TRUTH | ~100 to 150 each |
| G11-DART-PKGS, G11-RUST-PKGS, G11-GO-PKGS (**required**) | `feat(scale): -pkgs for <lang> (chain and dispatch over many packages)` | the language's A and B | ~100 to 150 each |
| G11-SMOKE | `chore(ci): build every shape at N = 1000 and the packages forms in the language jobs` | all A/B/C and PKGS | ~50 |
| G11-DOC | `docs: describe the scale generator (DESIGN.md §7, usage)` | the A/B/C and PKGS tasks | docs |
| G11-CHECK | `docs: G11 check` | all, PKGS included | docs |

### Task bodies

**G11-CORE.** Create `harness/scale` with `scale.go`, `writer.go` and the CLI wiring of `gen-scale` and `check-scale` in `harness/cmd/harness/main.go` (flags as in section 2.2; both commands exist but a language is `not implemented yet` until its base lands). `scale.go` has `Program`, `Source`, `Flow`, `Meta`, `Options` (lang, shape, n, types, per-file, pkgs), `Generate` (dispatches to a language renderer registered by name), the writers of `flow.jsonl` (sorted, keys sorted, section 3) and `meta.json` (copy `lang_version` and `toolchain` from `truth/<lang>/_meta.json` of `-root`), and the in-process determinism check (generate twice, compare). `writer.go` is the line builder that returns the line and column of a marked token. Tests: the writer's positions, the two writers against golden strings, the CLI's refusals (unknown shape, `-n` below 3, `-out` that holds foreign files). **Does not** import anything from `harness/truth` except its exported constants and the meta reader, and `harness/truth` does not import `harness/scale` (state it in a test with `go list -deps`, like `TestRustTakeGoFilesAreListed`). No shape or language yet; no `perf/` yet.

**G11-TRUTH.** `shapes.go`: for each of the six shapes (the packages form reuses `chain` and `dispatch`) the language-neutral description of section 1: `Units(n)`, for each unit the source and sink calls it holds and the reach, and `Rows(n, lane)` that turns reach and the writer's positions into the rows (positives, one control per sink by the cyclic rule, the implicit row of `chain`). Tests: for N = 3 and 12, the counts of section 1.2's table (functions, sources, sinks, rows) as numbers in a table test, the cyclic control rule, `id` uniqueness, and, per shape, the reach written out as the table of section 1 (source 0 reaches sinks 0..N-1 and N+1 for `chain`, and so on). The shapes are written as short Go tables, "the meaning table of the shape", and a comment in each says what it makes. No language text.

**G11-DART** (RUST, GO alike, with their language words). `dart.go` with the support file `bench.dart` (section 2.4), the `Lane` values of `lane.go` for Dart (section 5: put `lane.go` itself and its table test here if it is the first base that lands, else extend it), the file splitter (units into `u%04d.dart`, imports between files), `run.dart`, the build (`dart compile kernel`) and run with `-flows`, `check-scale -lang dart`, and the two `group` parts of section 4.2 in `scripts/ci/dart.sh`. One shape, `callsites`, is rendered as the proof (so a base task produces `perf/dart/callsites/n3` and `n12`, the first committed programs and the first run of the check); the other five come in A, B, C. Tests: the generated text of `callsites` at N = 3 against the sketch of section 1.5, the splitter at `-per-file 5`, and the dart-requiring tests skip when `dart` is not on `PATH` (CI has it). **Rust:** `rust.rs` text (`Cargo.toml` and `main.rs` with the `mod` lines), `rustc` build as `take-truth` does, the 256 MiB thread; **Go:** `go.mod`, `go build`. **Does not** touch `truth/`, `fixtures/` or `.github/workflows/`.

**G11-<L>-A (`chain` and `scc`), -B (`callsites`/`dispatch`; in the base's language `callsites` is already done, so -B is `dispatch` and the base's `callsites` is not repeated), -C (`nest` and `closure`).** Add the renderer of the two shapes for the language (units to text for both lanes, the lane's `Step` and `Cond`, the references between files), add the shapes to `scale.Committed` for the language, regenerate `perf/<lang>/<shape>/n3` and `n12`, and run `check-scale -only` on them. Tests: the text of N = 3 against the sketch of the plan, `-per-file 5` at N = 12 puts the cross-file calls where expected, the check passes. -C in Rust measures the recursion limit of `nest` (section 1.6) and writes what it finds in the pull request, and `closure` there uses `&dyn Fn`. Each task touches its own renderer file section and its own `perf/<lang>/<shape>/` directories, so the three of a language can run in parallel (the support file is the base's).

**G11-<L>-PKGS (required).** `-pkgs P` for the language, section 1.10: `chain` as a line of P packages (the last function of `p_k` calls the first of `p_(k+1)`) and `dispatch` as a star (`api` holds the interface, `p0 ... p(P-1)` the implementations, the entry package imports all). Go: directories `p0/...`, module path `scalebench/p<k>`, exported names, `bench` and `api` as packages; Dart: relative imports of directories; Rust: `mod p<k>;` with `p<k>/mod.rs` and `pub`. The rows are those of the unsplit shape, with the positions of the split files (`p3/u0000.go:2:25`); `-pkgs` above 1 on `scc` is refused with a message that names the Go cycle rule; `-pkgs` above N is refused. Commit `perf/<lang>/chain/n12-p3` and `perf/<lang>/dispatch/n12-p3` (3 packages, `-per-file 5`), regenerate, run `check-scale -only` on them. Tests: the layout and imports at P = 3 (no cycle: Go builds), the refusals, the positions. It also gives a user the sweep of P of section 7.

**G11-SMOKE.** A `scale-smoke` part in each `scripts/ci/<lang>.sh` that generates each shape at N = 1000 (int lane) and `chain` and `dispatch` with `-n 1000 -pkgs 100` into `$RUNNER_TEMP` and builds them without running, in parallel; measure the job's added time on the pull request's own CI and write it in the body. If it is over 45 s in any language, move that language's part to a scheduled workflow instead (a separate task needing the user's approval for the workflow) and say so; if CI shows a shape that does not build at 1000 (the Rust `nest`), cap its N in `scale.Limits` with the reason.

**G11-DOC.** Replace the performance paragraph of DESIGN.md §7 by a link and a section "Scale generators" with the shapes' table, the CLI, the output and the truth format of sections 1 to 3 (written from the code, as built), add the usage of section 7, and the `perf/` entry to the repository layout of §5. Prose only: `docs:`.

**G11-CHECK.** The closing task, like the G9 and G10 checks: on main with everything merged, check that the CLI, formats and DESIGN.md agree, count programs, rows and lines per language, run `check-scale` once at N = 30 and 100 (not committed), measure the CI time (the job times, the added step times, the smoke) and compare with section 6, and record the conditions of goals.md §3 one by one with their evidence in DESIGN.md ("G11 check"). Docs only, plus whatever number the check finds wrong, as a follow-up item, not fixed in this task.

## 9. Open questions

The answers of the review of PR #406 are taken in: the shapes are these six plus `callsites` and the many-packages form is required (section 1.10, `G11-<L>-PKGS`); the smoke build is in the pull-request CI under 45 s per job, else on the schedule (section 6, `G11-SMOKE`); Dart and Rust are queued before Go; follow-up 572 is the fixture generator's and goes to G13 (section 5b). Left:

1. **A reason for G11 to need shared snippets in the fixture generator.** Section 5b sends it to the G13 design and found no reason otherwise. If there is one, it becomes a fixture-side task before the shape tasks.
