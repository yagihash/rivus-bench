// Package truth drives `harness take-truth`: it runs the generated fixtures and writes the ground truth
// (cfg, calls and flow lines, docs/SPEC.md §2) from what the run observed. It is the central package of
// the take; the other packages explain their own part and point here. Stdlib only.
//
// # The whole flow
//
//  1. Mark the fixture. `harness generate` (package gen) renders the fixture of each row in state `template`
//     from templates/<lang>/ and the table (package table): a function `fixture()` with the code under test,
//     marks `t(n)`, decisions `d()` and, as the first statement of every function, a probe `p("<callee id>")`.
//     The generated files are committed; a generator change shows as a diff, and CI regenerates them and
//     fails on a difference.
//  2. Run it and observe. The driver of the language (harness/rt/<lang>, copied into each fixture by
//     generate) runs all decision sequences in one process (below) and prints the marks, the calls and the
//     activations of each run as JSON. take-truth builds a copy of the fixture with the end-recording
//     wrapper (package wrap), runs the driver, and maps every position of the copy back to the committed
//     fixture. Nothing is written by hand: the truth is a function of the fixture and the toolchain.
//  3. Write the truth. take-truth merges the runs into the cfg lines (marks of the whole run and of each
//     function), the calls lines (call site -> callee, implicit calls included) and, for a row with a
//     meaning entry, the flow lines (the value flow checked against the meaning table, flowcheck.go). The
//     lines are canonical JSON (canon.go): keys sorted, so a rerun is byte-identical. `_meta.json` records
//     the toolchain that took them (see "Versions" below).
//  4. CI takes it again and compares. scripts/ci/<lang>.sh runs generate and take-truth on a clean checkout
//     and fails when `git diff` of fixtures/ or truth/ is not empty (see scripts/ci/lib.sh). For Rust, the
//     input hash (inputs.go) lets a pull request take only the fixtures whose inputs changed, and
//     `-verify-inputs` checks that the recorded hashes match the tree.
//
// Language specifics are in the doc comment of the runtime of each language: Go in harness/rt/go (package
// rt), Dart in harness/rt/dart/lib/rt.dart, Rust in harness/rt/rust/src/rt.rs, and for what the take reads
// from the source in golang.go, dart.go and rust.go of this package. Only what is the same for all three
// is here.
//
// # Marks, d() and exploring the decision tree
//
// A fixture is a generated source file with `t(n)` (append n to the current run's mark list), `d() bool` (the
// next decision) and a function `fixture()` with the code under test. The runtime files define t, d, p (the
// probe) and a driver main that runs all decision sequences in one process:
//
//	explore(prefix = []):
//	    run fixture() with d() answering prefix[i] for i < len(prefix), and false afterwards
//	    record the marks, the calls and the number of d() calls n actually made
//	    answered = prefix padded with false up to length n    # what the run really answered
//	    for i in len(prefix) .. n-1:           # decisions answered by default
//	        explore(answered[:i] + [true])
//
// (Example: prefix = [], n = 3 gives answered = [F,F,F] and the children [T], [F,T], [F,F,T].) This is a
// depth-first walk of the decision tree; every leaf is one run. The default answer is false, so the walk
// terminates if every loop is bounded. The bound is set in the template, not in the runtime: a loop template
// reads `for n := 0; n < 2 && d(); n++`, so each loop iterates at most twice (the bound K=2). The limit for
// one fixture is 6 d() calls per run; the generator checks it statically on the template and the driver also
// aborts with an error above 8 (MaxD). Exploring in one process avoids a process start for each of up to
// 2^6 sequences (a Dart VM start is about 0.3 s).
//
// d() needs no environment variable, file or process argument for the in-process walk: a global holds the
// current prefix and a cursor, and d() returns prefix[cursor++] when cursor < len, else false, and counts
// the call. For `fresh_process` fixtures the sequence is passed as the first argument (`--seq 1,0,1`).
//
// Isolation. Between runs the driver clears the marks and the call log. To catch state that leaks between
// runs it runs the all-false sequence first and again last; the two results must be equal, else the fixture
// must be marked `fresh_process` (or the template fixed). Fixtures that depend on process-level state (Go
// init order and package-level initialization, Dart `late` top-level and static initializers, Rust `static`
// lazy state) set `fresh_process: true` in the table, and the driver is started once per sequence for them.
// That mode is slow (about 20 s per row in Dart): use it only where a value is set once per process.
//
// Non-determinism. Fixtures never contain map iteration, `select` with several ready cases, goroutines,
// isolates or threads that run concurrently without synchronization, or Future completion races. Where a
// kind requires concurrency, the template either (a) forces one ordering with synchronization it owns
// (unbuffered channel hand-off, `await` of the only pending future, `join` right after spawn) and calls t()
// only in the part whose order is forced, or (b) is a `nondeterministic` row for the part that is not (which
// of two ready `select` cases runs is random by specification, so `select` is `template` for the
// one-ready-case form and the `default` form, and `nondeterministic` for the several-ready form). A
// nondeterministic row has a fixture and the truth that is deterministic: each function's `scope: func`
// mark sequences and the calls. The `scope: run` line is not taken, since the interleaving of its marks is
// up to the scheduler: the file has one run line, {"scope":"run","omitted":"nondeterministic",...}. For the
// func lines to be the same in every run, the template keeps each goroutine (thread) in a function of its
// own, calls d() only in the spawner, and makes the spawner wait for each child to have started (its probe
// has run) before the next spawn. The driver runs each decision sequence rt.Repeats (8) times
// (rt.ExploreND), and the isolation check compares the runs without the order of marks, calls and
// activations. A choice the language makes (which ready `select` case runs) is not a mark: the case bodies
// call rt.Chose(id), the row's `ready` lists the ids of the cases that are ready (made from the table, not
// from runs), and take-truth writes that set into the `scope: func` line of the function holding the select
// as `choices`, and fails when a run took an id outside it or no run took one. Truth of concurrency rows
// records `order: forced` (the row's `order` field, copied to every cfg and calls line of the fixture).
//
// # Observing calls, implicit ones included
//
// The requirement is: call site position -> called function, including implicit calls, taken by running.
// Mechanism, the same in all three languages: a probe p("callee-id") is the first statement of every
// function defined in the fixture (the generator writes it; the callee id is generated from the declaration,
// `<file>:<line>:<col> Name`). On entry the probe captures the caller's frame (the position of the
// instruction that called us) and appends (site, callee) to the call log. No change is made to the code
// under test other than the probe, so implicit calls (which the runtime makes, not the source) are seen
// exactly where the runtime makes them. How each language reads the caller's position is in its runtime's
// doc comment.
//
// Which edges are in the truth. The call-graph truth has only edges whose callee is a function defined in
// the fixture. Calls into the standard library from the fixture (`sort.Slice`, `fmt.Println`) are not edges
// of their own, except as follows.
//
// Calls made from inside the standard library (all three languages). The probe does not take the immediate
// caller when that frame is outside the fixture (`fmt` calling String(), `sort` calling Less, `errors`
// calling Is/Unwrap, `slices.SortFunc` calling a closure; Dart List.sort comparators, Iterable.map,
// Future.then callbacks run from dart:core and dart:async; Rust likewise). It walks up the stack to the first
// frame whose file is the fixture file and uses that as the `site`, and the record gets `via: "std"`. (A Go callee that a
// function of a dependency calls, the frame right above it being of a module of the module cache, gets via "dep" instead: only the
// kind dep-callback claims it, and its row has no `via`.) The
// record also carries `via_entry`: the standard-library function the fixture called to get there (`sort.Slice`,
// `fmt.Println`, `List.sort`); this keeps the std entry point in the truth although std functions are not
// edges. `via_entry` is never a runtime-internal name, and it is never read from the frames of a run, so a
// toolchain bump cannot change it: Go takes it statically from the call site (gostatic.go: the function the
// std call at the site names, as written, `pkg.Func` with pkg an import of the fixture, where the site is the
// call or the range statement whose iterator is a call; a call of a local that holds the result of
// sync.OnceFunc is `sync.OnceFunc`, a reflect.Value's Call is `reflect.Value.Call`, and a method of a local whose
// declaration writes a type of an imported package is `pkg.Type.Method` (`sync.Map.Range`); a site of another
// form makes the take fail; the name is also refused when it is `runtime.`, `internal/` or a
// `(*T)` method). Dart takes it statically too (dartstatic.go: the static type of the receiver and the method
// name as the fixture writes them, from a list literal, a typed local, a `var` with an understood
// initializer, a fixture function with a declared return type, or `.map` / `.toList` on those; where that text
// matching cannot tell the type, the pinned `analyzer` gives the static type from the resolved AST
// (grammar/dart/bin/receiver_types.dart), which also names a top-level function of the SDK (`jsonDecode`, its name alone), and a `dynamic`
// or unresolved receiver makes the take fail). Rust
// reads it from the source too (see rust.go). Where the source calls no API, there is no `via_entry` and the record has a `via_syntax`
// instead (docs/SPEC.md §2.2). Name normalization applies to `via_entry` only and only for Rust (Go and Dart
// take the name from the source): generic arguments and the `::{{closure}}` and hash suffixes are dropped,
// keeping the path of the item. If the immediate caller is already in the fixture, `via` and `via_entry` are
// absent. Positions in the truth are therefore always fixture positions, never GOROOT or SDK paths. The
// truth of the Go `sort` and `slices` trap rows (`sort-sort`, `sort-slice`, `slices-sortfunc`) follows the
// order in which Go's sort internals call Len, Less and Swap or the comparator, which is observed and not
// specified, so a toolchain bump may change those files; such a diff is not a regression.
//
// Classifying implicit. A call is `implicit: true` when the call-site position holds no call expression for
// that callee. The classification comes from the template row: each row lists `implicit_calls: [...]`, the
// kinds the template is built to trigger. The check goes both ways and fails the run in either case: (1) a
// listed implicit call that is not observed; (2) an implicit call that is observed and not listed in the row
// (the table does not know about it, so either the table or the template is wrong). Explicit calls are not
// listed; an observed call is explicit when its site holds a call construct for it. This is a test of the
// template, not written truth. The check must not be loosened: a take never accepts an observed implicit
// call that the row does not list (fix the row's `implicit_calls` or the resolver's patterns instead). The
// combos take resolves with `implicit_calls` plus `flow_implicit_calls` (table.Row.ComboKinds): a listed
// kind that nothing observed is allowed there (its fixture has no `fixture()` part), and an observed
// implicit call that no listed kind claims still fails.
//
// # Activations and their ends
//
// The probe also opens an activation (one call of the function), and the function's own exit closes it, so
// the run records for each call how it ended, taken from the runtime and not inferred from marks. Per run
// the driver writes `acts`, in the order of entry: {"callee", "entry", "end", "nested"}, where `entry` is the
// number of marks made before the call started, `end` is `return`, `panic`, `goexit` or `blocked` (Go) /
// `return` or `throw` (Dart) / `return` or `panic` (Rust) for that call (not for the run), and `nested` is
// true when another activation of the same callee was still open when this one started (recursion). A run in
// which an activation did not end is an error. The code that records ends is a wrapper added only at
// take-truth time, to a copy of the fixtures in a temporary directory (package wrap); the committed fixtures
// never hold it, so the syntax the tools analyze is what the template wrote. The copy has the same line
// count, and every position the run reports is mapped back to the committed fixture before it is written.
//
// # Control flow (cfg) truth
//
// The cfg truth is the set of mark sequences over all explored decision sequences, for the whole run and per
// function. A decision sequence that cannot happen (d() answers beyond the last call) is not part of the
// truth, because the walk only extends sequences when a d() call was made. Executions that have the same
// marks and the same end (`return`, `panic`, `throw`; Go also `goexit` and, for an activation only,
// `blocked`) are merged into one; executions with the same marks but different ends stay apart (key: marks +
// end). The decision sequences of the merged runs are kept in `d`, sorted.
//
// Which function a mark is in. A mark number says nothing about where it is, and nothing in the harness tells
// functions apart by ranges of numbers (a template may compute a number, `rt.T(10 + n)`). The function of a
// mark is a fact of the source, taken exactly: the runtime records, with each mark, the fixture line of the
// t() call (Go: runtime.Caller; Dart: the first fixture frame of StackTrace.current, written as `lines` in
// the driver output; Rust: Location::caller()), and the harness maps that line to the innermost function
// body that holds it (funcs.go). A function body is a block whose first statement is the probe (Go
// `rt.P("<id>")`, a range-over-func body `rt.PB("<id>")`; Dart `p('<id>');`, found in the source text with
// strings and comments stripped and braces matched from the probe's line, with no analyzer; Rust
// `let _a = p("<id>");`), and `<id>` is the function id of the calls truth (`name`, `"<pos> func-lit"`,
// `"<pos> range-body"`). A mark on the line that opens or closes a body is an error (the templates keep
// every t() on a line of its own), and so is a mark whose function was not called in that run (the calls log
// of the run is the check).
//
// Projected sequences. The whole-run sequence is all marks of the run in order, the marks of called
// functions included. The projected sequence of a function F in a run is the marks of F only, in the order
// they were made; a function that was called in the run but made no mark has the empty sequence, and a
// function that was not called in the run has none for that run.
//
// Several activations. A `func` line has one sequence per activation (one call), never two calls joined.
// The marks of F in a run are cut at each entry of F (`acts.entry`): the marks of F from one entry up to the
// next entry of F are one activation's sequence. Each sequence carries its own `end` from the runtime, not
// the end of the run: a callee that panics and is recovered by its caller has `panic` while the caller has
// `return`. Sequences are collected per function over all runs and deduplicated as a set, key: marks + end,
// with the decision sequences that produced each kept in `d`. So a helper called twice in a run gives its
// sequence once or twice, as the two calls differ, and a loop body entered twice is two short sequences, not
// one with an edge that is not in the function's control flow.
//
// Recursion. A function with a nested activation of itself in some run (`acts.nested`) cannot have its marks
// cut at entries, as the outer activation's marks continue after the inner one. For such a function the
// sequence is the marks of the whole run joined in the order they were made, with no `end`, and its `func`
// line has "activations":"joined". This is the only place where a sequence joins activations.
//
// # Versions and the input hash
//
// The language version is pinned in the repository and recorded with the truth: Go the `go` line of the
// fixtures' go.mod (loop variables are per iteration from 1.22; range-over-func needs 1.23), Dart the SDK
// lower bound in pubspec.yaml (patterns, records and extension types exist only from their version), Rust
// the edition (2024: the drop time of temporaries in `if let` scrutinees and of the tail expression of a
// block changed). The language version is the one of the pinned toolchain, so that every kind the lister
// prints can be written in a fixture; a toolchain bump changes the language version in the same pull request
// and the truth diff shows what changed. The committed truth is taken with CI's toolchain (go.mod's
// `toolchain` line, the `sdk:` pin in ci.yml, rust-toolchain.toml). `_meta.json` of truth/<lang>/ and
// combos/<lang>/ (and `meta.json` of a perf/ program) records the toolchain that took it, and take-truth
// and check-scale compare the local toolchain with it and print one warning line to stderr on a difference
// (the exit status is unchanged); CI's is authoritative.
//
// How CI runs the take, and the Rust input hash that lets a pull request skip unchanged fixtures, are in
// scripts/ci/lib.sh and inputs.go.
//
// # Workers
//
// A take runs one worker per CPU; each worker starts toolchain processes (dart VMs, go builds, cargo). On a local machine
// ask for fewer: `take-truth -j N` or the environment variable RIVUS_BENCH_JOBS=N (the flag overrides the variable; the
// default is runtime.NumCPU() when the environment variable CI is set, as on GitHub Actions, and min(runtime.NumCPU(), 4)
// otherwise). Every `go build` of the harness passes -buildvcs=false: the binaries are temporary, and VCS stamping would
// run `git status` on the whole repository in each worker. See Workers.
package truth
