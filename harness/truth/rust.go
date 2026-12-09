package truth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yagihash/rivus-bench/harness/gen"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// How the Rust truth is taken. The flow as a whole is the doc of this package (doc.go); this is what is
// Rust's own. The driver (harness/rt/rust/src/rt.rs) reports the real column of every call site from std's
// Backtrace (see its header), so nothing is restored from the source. Each fixture is a package of its own
// (fixtures/rust/<id>; harness/gen/rust.go says how it is generated).
//
// Build. For each fixture take-truth copies Cargo.toml and main.rs into a temporary tree with the layout of
// the repository (a link to harness/ makes the driver's #[path] hold), writes the wrapped fixture.rs there and
// builds it in debug (cargo build --offline, a target directory per fixture; a fixture with no dependency
// goes through rustcArgs directly). The wrapper (harness/wrap/rust.go) is one edit per function:
// `let _a = p("<id>");` becomes `let _a = p("<id>").guard();`. The guard is dropped when the function is left
// and ends the activation as `return`, or as `panic` when a panic that began inside the function is
// unwinding (rt.rs). No line moves, and the edit is on the probe's line, after the call of p, where no call
// site is; the map back to the committed columns is still applied.
//
// Modes and runs. One mode (`run`). The driver explores the decision sequences in the process, or runs one
// --seq per process for a fresh_process row. The function of a mark is found from the line of its t() call
// (Location::caller()) and the body whose first statement is `let _a = p("<id>");`.
//
// Calls. Positions are those of the backtrace: the column is the start of the callee's name, the site of a
// call made from inside std is the first fixture frame above it, and `via: "std"` is set. A call is explicit
// when it has no `via` and the source at its position is `name(`, `name::<T>(` or a path ending in the name,
// or a call `f(` of a variable that an earlier `let f = name;` or `f = name;` binds to the function (a
// function pointer) or of the alias of `use path::name as f;`; every other call is implicit and exactly one
// kind in the row's implicit_calls must claim it, and each listed kind must be observed (both ways; see the
// doc of the package). `via_entry` and `stmt` are never read from the frames: a kind is added to
// rustConstructs together with the template that needs it and with the static reading of the call
// expression at the site (as written, std only). An implicit call that no listed kind claims fails the take
// instead of being guessed.
//
// Notes on kinds (the kinds and their site/stmt/via are docs/SPEC.md §3; the shape each one reads from the
// source is next to its entry in rustConstructs):
//
//   - for-into-iter, for-next, for-iter-callback: the site is the iterable of the loop and stmt its `for`
//     keyword, both read from the source line; the into_iter and next of std's own types are no edges.
//   - try-from: the From::from that `?` on a Result calls to convert the error is made from std's
//     FromResidual::from_residual (checked on the toolchain), so it is via std with via_syntax
//     "try-operator"; the site is the start of the operand (`step()?`) and stmt is the `?`. Limit: the
//     operand is read up to the first `;`, `{`, `}` or `"` of the line and must hold one `?`; a nested
//     operand (`a()?.b()?`) would give the inner `?` as stmt, so the take fails until a template needs it.
//     Only a From impl written in the fixture is observed: the conversion of `?` between std's own types is
//     a std impl and the probe sees no function of the fixture in it, so TryPropagationExpression#result uses
//     two error types of the fixture and its `From<Low> for High` is the call in the truth, on the error path
//     only. `?` on an Option calls only std's FromResidual: it has no call in the truth, only the control
//     flow (the early return of None).
//   - Operators on a fixture type (op-binary, op-compound, op-unary, op-deref, op-comparison): a row lists one
//     when its template has a type with its own impl of the operator's trait and applies the operator to it,
//     next to the same operator on integers of std, where nothing of the fixture is called (the built-in
//     operation is no call). `==` calls eq and `!=` calls the provided ne of std, which calls the eq of the
//     fixture (via std); `<`, `<=`, `>`, `>=` call the provided lt, le, gt or ge of std, which call the
//     partial_cmp of the fixture, the only method of PartialOrd that the fixture writes. What is recorded is
//     what is observed: the call that the fixture's own method makes into std (`self.v.partial_cmp(&o.v)`) is
//     no edge. The site is the start of the expression (its left operand, as the backtrace says), stmt is
//     the operator, and there is no via_entry because the source calls no API. via_syntax is written only
//     when the call has a via (`!=`, `<`, ... on a fixture type); `==` and every arithmetic operator on a
//     fixture type are called by the fixture itself. `*` on a reference or a Box of std is built in and calls
//     nothing (DereferenceExpression#builtin). The binary kinds claim a call only when the source from the
//     site is `operand OP operand` and the callee is the method that OP names (the table rustOpKind).
//   - A call through a function pointer is explicit (CallExpression#fn-pointer): the source writes `f(x)`,
//     the callee is the function that `f` holds. The site is the start of `f`, which is not the callee's
//     name, so the resolver also takes `ident(` as the call when an earlier line binds the variable to it
//     (`let f: fn(i32) -> i32 = double;`); a call the source does not show as a call (`for x in make()`) is
//     not read this way. A closure called through its variable is explicit too (ClosureExpression#fn,
//     #fn-mut, #fn-once, #move): the callee's id is `fixture.rs:L:C closure` (the position of its opening
//     `|`), and the resolver takes `ident(` as the call when an earlier line binds the variable to a closure;
//     the mark order shows the capture (`move` copies a Copy value, so the original is unchanged). A
//     closure's probe stands in its block body (a closure with an expression body is a generator error). A
//     call written `<Dog as Named>::id(x)` (site: the `<`) or through a parameter of the enclosing function
//     (`f(1)` in `fn apply<F: Fn(i32)>(f: F)`) is explicit, like a call through a function pointer. A
//     tuple-struct or enum-variant constructor (`W(x)`) calls no function of the fixture, so it has no edge.
//   - extern-symbol (trap row): a `#[unsafe(no_mangle)] extern "C" fn` is declared again in an
//     `unsafe extern "C"` block of the same crate and called as `unsafe { ffi::greet() }`. The source reaches
//     only the declaration (an item with no body); the linker connects it to the definition. The probe
//     stands in the definition, so the callee is the observed frame (the definition's position), never read
//     from the syntax, and the site is the call in the fixture; ResolveRust claims an edge for it when the
//     callee's definition has no_mangle among the attributes above it and the source at the site is a call
//     of its name, which would otherwise read as an explicit call.
//   - auto-deref and op-index: auto-deref is the Deref::deref (or DerefMut::deref_mut) that a field access
//     `w.f` or a method call `w.m()` makes when `w` is a fixture type that derefs to the type that has the
//     field or the method (FieldExpression#deref, MethodCallExpression#auto-deref); the method `m` itself is
//     an explicit call as any other. The site is the start of the expression (`w`), stmt is the `.`, and
//     there is no via. op-index is the Index::index or IndexMut::index_mut of a fixture type that `b[i]`
//     calls; the backtrace gives the `[` as the site, which is also the stmt. Indexing an array or a slice of
//     std is built in and calls nothing; an index out of bounds panics (IndexExpression#array-oob,
//     end "panic"). A `panic!` that ends a call is recorded as end "panic" of the call and of the run (the
//     driver's catch_unwind): ReturnExpression#return-value has one. `panic!` itself is a std macro (a trap
//     row) and makes no edge.
//   - derive (TraitImpl#derive-clone, #derive-partial-eq, #derive-debug): `#[derive(T)]` makes the compiler
//     write `impl T for S`; the function it writes has no probe, so it is no edge, and the call it makes to the
//     field type's own impl (Id::clone) is the edge the probe sees. See rustDeriveTraits for the positions.
//     stmt is the trait named in the `#[derive(..)]` above the type (for Debug, the site), found in the
//     source; a derive that is not there fails the take. Only the traits of rustDeriveTraits are read; a
//     derived trait outside it needs its own entry there. A cfg_attr(pred, derive(..)) is read when pred
//     holds, evaluated for true, false, debug_assertions and all/any/not of them (the vocabulary of the
//     fixtures; an inactive one above an active one is skipped, and any other predicate is not the derive,
//     so the take fails).
//   - drop (group "drop and temporaries"): the call is made by drop glue (core::ptr::drop_glue::<T>, which
//     the probe skips as glue), and the frame above the glue is the fixture function itself, so the call has
//     no via (checked on the toolchain): the site is the end of whatever owned the value, as the backtrace
//     gives it, and stmt is the same position, since the end is the cause and the source names nothing
//     earlier that is not a guess (the `let` of the value cannot be told from the `}`). The static reading of
//     the site, from the source line, is one of: a `}` (the end of a block or function: locals in the
//     reverse order of their declaration, the fields of a struct in the order of its declaration, a
//     parameter at the end of the function it was moved into, the values owned by a scope that a panic
//     unwinds, the temporaries of the condition of an `if let`, which end at the `}` of its then block, and
//     the temporary of a `match` scrutinee, which ends at the `}` of the `match`), or a `;` (the end of the
//     statement whose temporary it is: its column is that `;`, a position inside the line), or the start of
//     an assignment `place = new` (the old value of the place is dropped there, after the right operand was
//     evaluated: AssignmentExpression#drop-old; the reading is the place followed by a single `=`, so a
//     comparison or a compound assignment is not claimed), or the last character of the tail expression of a
//     block that has no `;` (its temporary ends there, before the locals of the block: edition 2024,
//     BlockExpression#tail-temporary; the reading is a single character that ends its line). So a binding
//     that moves a value out of its owner (a pattern by value) shows as a drop at the end of the arm, and a
//     `ref` binding as a drop at the end of the owner's scope. An explicit `drop(x)`, `mem::drop(x)` or
//     `std::mem::drop(x)` is the call of std's function that takes the value: via std, the site is the
//     start of the call, and via_entry is std::mem::drop (a site spelled core::mem::drop(..), or
//     `mem::drop(..)` / `drop(..)` with a `use core::mem..` in the source, gives core::mem::drop; read from
//     the source, not from the frames). via_syntax is not written for drop (the writer writes it with via).
//     Edition 2024 timing is in the truth as the order of the marks and the site: the temporary of an
//     `if let` scrutinee is dropped before the `else` branch (IfExpression#if-let-temporary: the marks of
//     drop come before those of the else branch, and in the then branch after them; the site is the `}` that
//     ends the then block in both), and the temporary of a block's tail expression is dropped before the
//     block's locals (BlockExpression#tail-temporary). The `match` scrutinee did not change in edition 2024,
//     and MatchExpression#scrutinee-temporary is the counterpart of if-let-temporary: its temporary lives to
//     the end of the whole match, so the mark of drop comes after the arm body in both runs, and the site is
//     the `}` that ends the match. In a let chain (IfExpression#let-chain, each condition failing once) the
//     temporaries of the lets are dropped in reverse order of their evaluation, at the same `}` whichever
//     condition failed. A panic that unwinds a scope drops its values at the `}` of the scope
//     (BlockExpression#drop-unwind, end "panic"). A value that was moved away has no drop at the end of its
//     scope: its drop is the one at its new owner's end (the callee's `}`, or the `drop(x)`), and the cfg
//     marks placed in drop give the order. A conditional move leaves both: one run drops at the `drop(x)`,
//     the other at the `}`. What is not claimed fails the take (a Vec or Box of values drops its elements
//     from a Drop of std: via std at a `}`, which no kind claims).
//   - Inline assembly (inline-assembly.*, x86_64 only, kind asm-call; checked on the toolchain). Every
//     template is in `#[cfg(target_arch = "x86_64")]` blocks and its row has `arch`: this is the one use of a
//     predicate that depends on the target, and the reason that the truth of these rows is taken in CI
//     (linux x86_64) and not on a developer's machine, where the block is not compiled (the rest of the
//     fixture, t(1) and t(9), is). The block is code that the compiler does not read: an asm! is one statement
//     with operands, and what the truth can see of it is what the operands say. A `label { .. }` operand is a
//     block of Rust the assembly can jump to: the statements in it are in the same function, so the edge is
//     only in the marks (a `jnz` that d() decides makes the marks of the block appear in one run and not in
//     the other). A `sym f` operand names a function that the template calls with `call {f}`: the probe of f
//     sees a caller frame with no frame of its own for the block, so the frame above it is the function that
//     holds the asm!, at the start of the `asm!(` macro (the position the backtrace gives for the whole
//     block, not the line of the call instruction), and the source has no call expression there: asm-call,
//     site and stmt the start of `asm!(`, no via. The take reads the source for it: the asm! at the site (its
//     operands one per line, ending at the line `);`) must have a sym operand that names the callee, or the
//     take fails (rustAsmSym). `options(noreturn)` ends the run at the block: nothing after it runs, and the
//     template leaves through a label operand that returns. The operands in, out, lateout, inout, inlateout
//     and const only move values in and out, and the options, clobber_abi, the register classes and the
//     template string forms change what the compiler may assume or how the template is written, not what
//     runs, so the truth is the same cfg and calls as for any function. The structural n/a rows are
//     AsmOperand and RegSpec (alternations); AsmArgs has a template of its own.
//   - Conditional compilation (CfgAttribute, CfgAttrAttribute, CfgSelect; no new kind). A false cfg removes
//     the item, statement, arm or cfg_attr before anything else reads it, so the truth only has the calls and
//     marks of what is left (two functions with one name under opposite cfgs are one function; `cfg!` is a
//     bool in an expression and both branches stay in the program, cfg_select! keeps the first arm whose
//     predicate holds). The truth is committed from macOS and checked on linux, so a predicate that differs
//     by target (target_os, unix, windows, target_pointer_width, feature) is never used in a fixture; the
//     templates use debug_assertions (the fixtures are built in debug), true, false and all/any/not of them.
//     CheckRust (harness/gen/rust.go) does not count an attribute line's all(, any(, not( or cfg( as calls.
//   - Other attributes. The plain attributes are rows of attributes.OuterAttribute, one variant each: derive,
//     track-caller and must-use have templates, and the rest are n/a with the reason that they change the
//     diagnostics, the layout, the symbol or the build, not what runs. #[inline], #[inline(always)] and
//     #[inline(never)] (InlineAttribute#hint, #always, #never) are templates that show the truth is the same
//     with each, also `always` in a debug build (checked on the toolchain: the probe finds the function at the
//     same position, and the sites do not move); a diff between the three files would be a bug.
//     #[global_allocator] (OuterAttribute#global-allocator, kinds alloc and dealloc) makes std call the
//     static's alloc and dealloc for every allocation of the process, the runtime's own and the probes'
//     included, so the fixture's allocator is rt::Gate(Counting): the gate (rt.rs) forwards to Counting only
//     between arm(true) and arm(false) and never from inside itself (a thread-local flag: what a probe
//     allocates goes to System; arm is per thread too, so a fixture must not allocate from another thread
//     while armed), and the region has one Box::new(1) and its drop. The truth has the two calls and nothing
//     else; the site and the stmt are the line of the fixture that allocates or frees, the call of std,
//     via std and a via_entry taken from the source at the site. The shim (__rustc::__rust_alloc,
//     __rust_dealloc) that the attribute generates stands at the static, in the fixture file, so it is the
//     nearest fixture frame (checked on the toolchain), but the source has no call there; the probe skips it
//     and takes the first frame that is the fixture's own code (`attribute` in rt.rs, unit test
//     skips_the_global_allocator_shim). #[must_use] changes only the warnings. #[track_caller]
//     (OuterAttribute#track-caller) changes what Location::caller() gives, not the frames: tracked() reads
//     the line of its call and the same function without the attribute reads its own line, and the fixture
//     records the number as a mark. The calls of the truth are not moved by it.
//   - macro-expansion (group "attributes and macros"). A macro_rules! call is expanded before anything runs,
//     so the call that its transcriber writes (`step($n)`) is a call written once, in the definition, and made
//     from every invocation. What the backtrace gives for it is the debug info of the expansion, and that is a
//     choice of the macro (#[collapse_debuginfo], CollapseDebuginfoAttribute, checked on the toolchain): with
//     `no`, which is what a macro has without the attribute, the position is the call's own tokens in the
//     transcriber (an explicit call, and all invocations share the edge); with `yes` it is the invocation,
//     `name!(` (the delimiter may be (, [ or {), where the source writes no call: the kind macro-expansion,
//     site and stmt the start of the path of the macro, no via. The macros of the templates under
//     macros-by-example and macros say `yes`, so that the truth has the expanded calls at the invocation
//     site (one edge for each invocation, however many calls the transcriber has with that callee). A call
//     in an argument of an invocation (`twice!(step(2))`) keeps its own tokens and its own position in either
//     case: it is an explicit call, called once for each time the transcriber pastes it (`$e` is not
//     evaluated once; the marks show it). The collapse is for what a macro expands to in a body (an
//     expression or statements): the body of a function that a macro in item position declares keeps the
//     positions of its own tokens in the transcriber even with `yes` (MacroInvocation#item, checked on the
//     toolchain), so a call there is an explicit call. Only a macro of the fixture is read this way; the
//     macros of std are trap rows.
//   - Procedural macros (ProcMacroDeriveAttribute, kind proc-macro-derive; checked on the toolchain and in the
//     sandbox). A procedural macro has to be a crate of its own (proc-macro = true), and a local path crate
//     that uses only proc_macro of the toolchain works in the fixture layout and in the sandbox: no registry,
//     no syn, no quote (the macros of the templates read tokens with proc_macro::TokenTree and build the
//     output from text with str::parse), and cargo build --offline needs nothing else. So a fixture can bring
//     crates: the lines of its template after `//file: pm/Cargo.toml` and `//file: pm/src/lib.rs` are the
//     files of the crate pm/ in the fixture directory (`ext/` is the other directory allowed, a library
//     crate), generate writes a path dependency for each crate into the fixture's Cargo.toml, and take-truth
//     copies the whole directory but fixture.rs into the build tree. The crates are not wrapped and make no
//     marks. The code that a derive returns is made from text, so its tokens have the span of the call site,
//     and the backtrace puts the calls it makes at the derive macro's name in the `#[derive(...)]` list
//     (column of `Hello` in `#[derive(Hello)]`): site and stmt are that position, no via. The kind reads the
//     position from the source (a name in a derive list where no call is written) and does not tell two
//     derive macros of one list apart. CollapseDebuginfoAttribute#external uses the ext/ crate: a
//     macro_rules! of another crate that says `external` is collapsed to its invocation, and one of the
//     fixture's own crate that says `external` is not (the site is its transcriber). What is not done:
//     attribute-like and function-like procedural macros (no row of the Reference grammar is about them),
//     and a macro whose output is not made from text (Span::mixed_site(), Span::def_site(), tokens of the
//     input with their own spans).
//   - async. The executor is written in the fixture (std only, one thread): block_on boxes the future, polls
//     it in a loop with Waker::noop() (std's no-op waker) and a Context, and returns the Ready value; a
//     fixture future (Yield) is Pending on its first poll and Ready on the second, so the loop polls again and
//     the executor's t() in the loop counts the polls. The body of an async fn or async block is a function
//     with the probe as its first statement: it is entered at its first poll (async-poll, site the `poll(`
//     call of block_on; the Pin forwarding frames are glue, so no via), and its later resumptions are not
//     edges. An .await that polls a fixture future or an inner async body is await-poll (site the `await`
//     keyword). A block_on that polls the same body again adds no edge, so the order of the await points is
//     in the marks of the cfg (scope: run). AwaitExpression, AsyncBlockExpression#block/#move and
//     Function#async-fn use async.tmpl.
//
// Rows with `arch`. take-truth runs a row only when its `arch` is the machine's (GOARCH amd64 is x86_64);
// for another machine it copies the committed cfg, calls and flow files of the fixture into the result
// unchanged, so that neither the take nor -twice changes or deletes them, and a row whose truth is not
// committed yet has none. The truth is taken in CI (linux x86_64, scripts/ci/rust.sh), as a developer's Mac
// cannot run x86_64 asm!. Getting it into the repository: CI's "Check the Rust truth" step takes the truth
// like for every row, and when truth/rust differs from the commit it fails and prints the patch that makes
// it match (gzip and base64 between -----BEGIN PATCH----- and -----END PATCH-----, check_clean of
// scripts/ci/lib.sh); the developer runs `gh run view <run> --log-failed | scripts/ci/apply-patch-from-log.sh`
// and commits the result, and the next run finds no diff. No workflow file or secret is involved, and
// nothing writes to a branch from CI.
//
// _meta.json has "lang":"rust", "lang_version":"2024" and "edition":"2024" (the same value: the edition is the
// language version), "toolchain" as `rustc --version` gives it without the `rustc` word, "overflow_checks":true
// and "flow_sources" (the source values of the value-flow check). Overflow checks: the generated profile does
// not set overflow-checks, so the dev default holds: on. Arithmetic overflow panics only then, so the cfg
// truth (the panic branch and end "panic") of the rows that overflow depends on it, as Dart's assert depends
// on --enable-asserts: ArithmeticOrLogicalExpression + and *, CompoundAssignmentExpression += and *=, and
// NegationExpression - (`-i32::MIN`); with checks off they would wrap and run to the end with no panic.
// `_meta.json` records it from the profile (gen.RustOverflowChecks, and CARGO_PROFILE_DEV_OVERFLOW_CHECKS if
// set), and take-truth fails if it is off unless the committed _meta.json already says false.
//
// The flow check. For a row with a meaning entry, take-truth gives the copy it builds a main.rs whose
// rt::driver call is rt::driver_flows with the fixture's `pub fn flow_*` / ctrl_1 functions (the committed
// main.rs is unchanged), runs it with --flows once per source value and applies the shared check
// (flowcheck.go). A row with an `arch` is checked only where it is taken.
//
// Environment. On macOS, take-truth sets DEVELOPER_DIR=/Library/Developer/CommandLineTools and an SDKROOT for
// the builds (rustsdk.go), because the default developer dir resolves through /var/select/developer_dir,
// which the sandbox cannot read, and the Command Line Tools' ld can be older than the newest SDK next to it,
// whose .tbd files list architectures it rejects (`unknown architecture arm64e.x1-macos`). The SDK is chosen
// by trying: MacOSX.sdk, then the other MacOSX*.sdk from newest to oldest; each is tried by linking a tiny
// program with rustc, once per process, and the first that links is used. If none does, the take fails with
// a message naming both causes. To override, set DEVELOPER_DIR or SDKROOT yourself: if either is set, nothing
// is set. Linux (CI) is untouched. CARGO_HOME is the caller's (a directory under $TMPDIR in the sandbox).
//
// Debug info of the build. A fixture with no dependency is built by rustc directly (rustcArgs), with
// -C debuginfo=1 (the same as debug = 1 of the committed [profile.dev]), and -C split-debuginfo=unpacked on
// macOS (cargo's dev default; rustc's own default, packed, runs dsymutil, which the sandbox cannot). The
// fixtures with a path dependency still go through cargo. Checked on rustc 1.100.0, aarch64-apple-darwin:
// -C debuginfo=line-directives-only fails ("was not called from a function of fixture.rs with a known
// position": lines only, no column); line-tables-only fails ("no frame `<crate>::rt::p` in the backtrace":
// the symbol of the frames is not there); 1 works, and its object is the same size as line-tables-only, so
// a smaller setting would not have saved build time either. split-debuginfo=off and packed fail on the Mac
// of the sandbox; nothing smaller than 1 works, so the setting is kept.

// RustLang is the Rust part of the truth flow.
var RustLang = Lang{
	Name:    "rust",
	File:    "fixture.rs",
	Modes:   []string{"run"},
	Wrap:    wrap.Rust,
	Build:   rustBuild,
	Run:     rustRun,
	Resolve: ResolveRust,
	Spans:   RustProjections,
	Meta:    rustMeta,
	Flows:   rustFlows,
	Inputs:  RustInputs,
	// for the combos set (combos.go)
	FlowCalls:    rustFlowCalls,
	ResolveFiles: ResolveRustFiles,
	Extras:       rustExtras,
	BuildExtra:   rustBuildExtra,
}

// rustConstructs says, for each kind of implicit call a row may list, whether the source at the site is the
// construct that makes it: pre is the line before the site, text the line from it. A kind is added here with
// the template that needs it, together with the static resolution it needs (std only, from the template's own
// source; a site that cannot be read fails instead of being guessed).
//
// The three `for` kinds: the site is the iterable of the loop, `for PAT in <site>`, where the frame of the
// desugared loop makes the calls (checked on the toolchain: into_iter and next of a type written in the fixture have
// no std frame between them and the loop, so they have no `via`); the cause is the loop, so stmt is its `for`
// keyword. An iterator of std that calls a fixture function (`m.map(double)`) runs it from std's `Iterator::next`,
// which the loop called: `via: "std"` and `via_syntax: "for-iteration"`, since the source calls no API for it.
var rustConstructs = map[string]func(pre, text string, e Edge) bool{
	"fmt": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustCalleeIs(e, "fmt") && rustFmtMacros[rustMacro(text)]
	},
	"clone": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustCalleeIs(e, "clone") && rustMacro(text) == "vec"
	},
	"macro-eq": func(_, text string, e Edge) bool {
		m := rustMacro(text)
		return e.Via == "" && rustCalleeIs(e, "eq") && (m == "assert_eq" || m == "assert_ne")
	},
	"thread-spawn": func(pre, text string, e Edge) bool {
		return e.Via == "std" && rustSpawnRe.MatchString(text) && !rustScopedRe.MatchString(pre)
	},
	"thread-scope": func(pre, text string, e Edge) bool {
		// a scoped child (`s.spawn(f)`), or the closure that `scope(|s| ..)` itself runs
		return e.Via == "std" && (rustSpawnRe.MatchString(text) && rustScopedRe.MatchString(pre) || rustScopeRe.MatchString(text) && !rustScopedRe.MatchString(pre))
	},
	"for-into-iter": func(pre, _ string, e Edge) bool {
		return e.Via == "" && rustForHeaderRe.MatchString(pre) && rustCalleeIs(e, "into_iter")
	},
	"for-next": func(pre, _ string, e Edge) bool {
		return e.Via == "" && rustForHeaderRe.MatchString(pre) && rustCalleeIs(e, "next")
	},
	"for-iter-callback": func(pre, _ string, e Edge) bool { return e.Via == "std" && rustForHeaderRe.MatchString(pre) },
	"drop": func(_, text string, e Edge) bool {
		if !rustCalleeIs(e, "drop") {
			return false
		}
		if e.Via == "std" { // the value was moved into std's drop: `drop(x)`
			return rustDropCallRe.MatchString(text)
		}
		return e.Via == "" && (rustDropEndRe.MatchString(text) || rustDropAssignRe.MatchString(text))
	},
	// std's `alloc` / `dealloc` call of the `#[global_allocator]` static: the site is the line of the fixture that allocates (`Box::new(..)`) or frees
	// (`drop(x)`); the probe skips the shim that the attribute generates at the static
	"alloc": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustCalleeIs(e, "alloc") && rustBoxNewRe.MatchString(text)
	},
	"dealloc": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustCalleeIs(e, "dealloc") && rustDropCallRe.MatchString(text)
	},
	// a call that the transcriber of a `#[collapse_debuginfo(yes)]` macro writes: the backtrace has the invocation, `name!(`, as its position
	"macro-expansion": func(_, text string, e Edge) bool { return e.Via == "" && rustMacroInvocationRe.MatchString(text) },
	// a call made by the code that a derive *macro* of a crate of the fixture returned: the tokens have the span of the call site, which is the macro's name in the derive list
	"proc-macro-derive": func(pre, text string, e Edge) bool {
		return e.Via == "" && rustProcDeriveHeadRe.MatchString(pre) && rustProcDeriveNameRe.MatchString(text)
	},
	"derive": func(pre, text string, e Edge) bool {
		n, _ := rustCalleeName(e.Callee)
		tr := rustDeriveTraits[n]
		if tr == "" {
			return false
		}
		if e.Via == "std" { // `Debug`: the derived fmt hands the field to std's Formatter, which calls the field's fmt
			return rustDeriveAttrRe.MatchString(pre) && strings.HasPrefix(text, tr)
		}
		return e.Via == "" && rustDeriveFieldRe.MatchString(text)
	},
	"std-callback": func(pre, text string, e Edge) bool {
		_, ok := rustStdEntry(text)
		return e.Via == "std" && ok && !rustForHeaderRe.MatchString(pre)
	},
	// a call resolved by symbol: decided in ResolveRust, which reads the attributes of the callee's definition
	"extern-symbol": func(_, _ string, _ Edge) bool { return false },
	// a function that an `asm!` block calls with its `call` instruction (`sym f` operand): the backtrace position is the start of the macro
	"asm-call":   func(_, text string, e Edge) bool { return e.Via == "" && rustAsmRe.MatchString(text) },
	"async-poll": func(_, text string, e Edge) bool { return e.Via == "" && rustPollRe.MatchString(text) },
	"await-poll": func(_, text string, e Edge) bool { return e.Via == "" && rustAwaitRe.MatchString(text) },
	"try-from": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustTryRe.MatchString(text) && rustCalleeIs(e, "from")
	},
}

// rustBoxNewRe matches the text from the site of an allocation that std makes through the global allocator: `Box::new(`.
var rustBoxNewRe = regexp.MustCompile(`^Box::new\s*\(`)

// rustOpKind is a kind of implicit call that an operator on a type of the fixture makes (§2.6): the std::ops or std::cmp
// impl of the fixture is called, with no function of std between it and the expression, or with the provided method
// of std between them (`a < b` calls std's provided `PartialOrd::lt`, which calls the `partial_cmp` of the fixture: the call
// is `via: "std"`). The site the backtrace gives is the start of the expression, the left operand; the cause is the operator, so
// stmt is its column. Only the shape of the source is read: re matches the text from the site and its group 1 is the operator;
// callee is the name of the method (or, with `|`, one of the methods) that the operator calls in a fixture impl (what the row's impl writes, not the std method that
// the operator is defined by: `<` is read as `partial_cmp`, the only method of PartialOrd that the fixtures write).
// via_syntax is the name of the syntax: the source calls no API for the call.
type rustOpKind struct {
	syntax string
	re     *regexp.Regexp
	callee map[string]string
}

// rustOperand is the left operand of an operator expression in a template: a variable or a field of one, which may sit in parentheses (`(x == y) as i64`).
const rustOperand = `^\(*\w+(?:\.\w+)*\s*`

var rustOpKinds = map[string]rustOpKind{
	"op-binary": {"binary-operator", regexp.MustCompile(rustOperand + `(<<|>>|[-+*/%&|^])\s*[\w(]`),
		map[string]string{"+": "add", "-": "sub", "*": "mul", "/": "div", "%": "rem", "&": "bitand", "|": "bitor", "^": "bitxor", "<<": "shl", ">>": "shr"}},
	"op-compound": {"compound-assignment", regexp.MustCompile(rustOperand + `(<<=|>>=|[-+*/%&|^]=)\s*[\w(]`),
		map[string]string{"+=": "add_assign", "-=": "sub_assign", "*=": "mul_assign", "/=": "div_assign", "%=": "rem_assign", "&=": "bitand_assign", "|=": "bitor_assign", "^=": "bitxor_assign", "<<=": "shl_assign", ">>=": "shr_assign"}},
	"op-unary": {"unary-operator", regexp.MustCompile(`^([-!])\w`), map[string]string{"-": "neg", "!": "not"}},
	// `*w` calls deref, or deref_mut when it is assigned to (the source does not tell them apart, the callee does)
	"op-deref": {"deref-operator", regexp.MustCompile(`^\(*(\*)\w`), map[string]string{"*": "deref|deref_mut"}},
	// `b[i]` calls index, or index_mut when it is assigned to; the site the backtrace gives is the `[` (checked on the toolchain), which is the cause
	"op-index": {"index-operator", regexp.MustCompile(`^(\[)\s*[\w(]`), map[string]string{"[": "index|index_mut"}},
	// `w.f` and `w.m()` where w is a fixture type that derefs to the type with the field or method: the deref call is made at the start of the expression, the cause is the `.`
	"auto-deref": {"auto-deref", regexp.MustCompile(`^\w+(\.)\w+`), map[string]string{".": "deref|deref_mut"}},
	"op-comparison": {"comparison-operator", regexp.MustCompile(rustOperand + `(==|!=|<=|>=|<|>)\s*[\w(]`),
		map[string]string{"==": "eq", "!=": "eq", "<": "partial_cmp", "<=": "partial_cmp", ">": "partial_cmp", ">=": "partial_cmp"}},
}

func init() {
	for k, o := range rustOpKinds {
		rustConstructs[k] = func(_, text string, e Edge) bool {
			m := o.re.FindStringSubmatch(text)
			if m == nil {
				return false
			}
			for _, name := range strings.Split(o.callee[m[1]], "|") {
				if rustCalleeIs(e, name) {
					return true
				}
			}
			return false
		}
	}
}

// rustDeriveTraits maps the method that the code of `#[derive(T)]` calls on a field of a type of the fixture to T. The code is
// written by the compiler, has no probe and is no fixture function, so the call is seen from the position that the generated code
// carries (checked on the toolchain): the field (`id: Id,`) for `Clone` and `PartialEq`, with no `via`, and the `Debug` of the
// attribute for `Debug`, with `via: "std"` (the derived `fmt` calls std's `Formatter::debug_struct_field1_finish`, which calls
// the field's `fmt`). The cause is the trait in `#[derive(..)]`, which is stmt; the source calls no API, so there is no `via_entry`.
// `partial_cmp`, `cmp`, `hash` and `default` are the methods of `PartialOrd`, `Ord`, `Hash` and `Default`, which read like `clone` and `eq`
// (`OuterAttribute#derive` has `default`).
var rustDeriveTraits = map[string]string{"clone": "Clone", "eq": "PartialEq", "fmt": "Debug", "partial_cmp": "PartialOrd", "cmp": "Ord", "hash": "Hash", "default": "Default"}

var (
	rustDeriveFieldRe = regexp.MustCompile(`^\w+\s*:\s*\S`)
	rustDeriveAttrRe  = regexp.MustCompile(`#\[(?:derive|cfg_attr\(.*,\s*derive)\([^)]*$`) // a derive, or the derive of a cfg_attr (an inactive one has no call at its site)
	rustItemRe        = regexp.MustCompile(`^\s*(?:pub\s+)?(?:struct|enum)\b`)
)

// rustCfgAttrRe matches the start of a `cfg_attr(` attribute; rustDeriveListRe the `derive(..)` list that follows the predicate.
var (
	rustCfgAttrRe    = regexp.MustCompile(`^#\[cfg_attr\(`)
	rustDeriveListRe = regexp.MustCompile(`^\s*derive\(([^)]*)\)`)
)

// rustCfgTrue evaluates a cfg predicate of the vocabulary the fixtures use: `true`, `false`, `debug_assertions` (the
// fixtures are built in debug), and `all`/`any`/`not` of them. ok is false for any other predicate (a target or a feature), which a
// fixture never uses: the take then does not find the derive and fails.
func rustCfgTrue(pred string) (val, ok bool) {
	pred = strings.TrimSpace(pred)
	switch pred {
	case "true", "debug_assertions":
		return true, true
	case "false":
		return false, true
	}
	open := strings.IndexByte(pred, '(')
	if open < 0 || !strings.HasSuffix(pred, ")") {
		return false, false
	}
	name, args := strings.TrimSpace(pred[:open]), rustSplitTop(pred[open+1:len(pred)-1])
	var vals []bool
	for _, a := range args {
		v, ok := rustCfgTrue(a)
		if !ok {
			return false, false
		}
		vals = append(vals, v)
	}
	switch name {
	case "not":
		return len(vals) == 1 && !vals[0], len(vals) == 1
	case "all":
		r := true
		for _, v := range vals {
			r = r && v
		}
		return r, true
	case "any":
		r := false
		for _, v := range vals {
			r = r || v
		}
		return r, true
	}
	return false, false
}

// rustSplitTop splits s at the commas that are not inside parentheses.
func rustSplitTop(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	if strings.TrimSpace(s[start:]) != "" {
		parts = append(parts, s[start:])
	}
	return parts
}

// rustDeriveStmt finds the `T` of the `#[derive(..., T, ...)]` above the struct or enum whose field is on line (1-based): its line and column.
// A `#[cfg_attr(pred, derive(..., T, ...))]` counts when `pred` holds (rustCfgTrue); one whose predicate is false, or not of that
// vocabulary, is not the derive.
func rustDeriveStmt(lines []string, line int, tr string) (int, int, bool) {
	re := regexp.MustCompile(`\b` + tr + `\b`)
	i := line - 1 // the item may be on the line of the field (`struct S { v: T }`)
	for ; i >= 0 && !rustItemRe.MatchString(lines[i]); i-- {
	}
	for i--; i >= 0 && strings.HasPrefix(strings.TrimSpace(lines[i]), "#["); i-- {
		ln := strings.TrimSpace(lines[i])
		off := len(lines[i]) - len(strings.TrimLeft(lines[i], " \t"))
		list := ""
		switch {
		case strings.HasPrefix(ln, "#[derive("):
			list = ln[len("#[derive("):]
			off += len("#[derive(")
		case rustCfgAttrRe.MatchString(ln):
			rest := ln[len("#[cfg_attr("):]
			parts := rustSplitTop(rest[:strings.LastIndexByte(rest, ')')+1])
			if len(parts) < 2 {
				continue
			}
			if v, ok := rustCfgTrue(parts[0]); !ok || !v {
				continue
			}
			j := len("#[cfg_attr(") + len(parts[0]) + 1
			m := rustDeriveListRe.FindStringSubmatchIndex(ln[j:])
			if m == nil {
				continue
			}
			list, off = ln[j+m[2]:j+m[3]], off+j+m[2]
		default:
			continue
		}
		if m := re.FindStringIndex(list); m != nil {
			return i + 1, off + m[0] + 1, true
		}
	}
	return 0, 0, false
}

// rustPollRe matches the text from the site of a `Future::poll` that the fixture's own executor calls (`async-poll`): the callee is the body of an
// async fn or block, which the compiler turns into a future and which runs from its first statement at the first poll. Std's
// `Pin` forwarding sits between the call and the body, and its frames are skipped as glue, so the call has no `via`; the source
// writes `poll(`, the site, and that call is the cause (no stmt). A later poll of a body that is suspended resumes it in the middle: it
// is no call edge (a body's probe is its first statement), so a body appears once however often it is polled.
var rustPollRe = regexp.MustCompile(`^poll\s*\(`)

// rustAwaitRe matches the text from the site of an `.await` (`await-poll`): the awaiting body polls the future, which is the `poll` of a
// future written in the fixture or the body of another async fn or block. The site the backtrace gives is the `await` keyword
// (after the dot), the cause is that same expression (no stmt), and the call has no `via` (the body calls it itself, the glue
// is skipped). A future that is polled again after `Pending` is the same edge at the same site.
var rustAwaitRe = regexp.MustCompile(`^await\b`)

// rustStdCallbackRe matches the call of a std function at a site: the method name the backtrace gives as the column, from the
// start of the name.
var rustStdCallbackRe = regexp.MustCompile(`^(?:\w+::)*(\w+)\s*(?:::<[^()]*>)?\s*\(`)

// rustStdEntries is the std function that the source calls where std runs a fixture function (kind `std-callback`), by the name written
// at the site, which is the call that runs the function, not an adapter that only builds a lazy iterator (`map`, `filter` and
// `take_while` on an iterator run nothing; the call that drives them does): a consumer of Iterator, or a method of a slice or an
// Option that takes the closure itself. The name is as std documents it (`Iterator::fold`, not the path of the type that implements it)
// and is taken from the source, never from the frames of std (§2.3). A name that exists on more than one type (`map` on Option, Result and
// Iterator; `unwrap_or_else` on Option and Result) is listed once, for the type the templates use (`Option::map`): the text at the site
// does not tell the type, so a template that calls the other one gets the wrong entry, and has to use the listed type.
var rustStdEntries = map[string]string{
	"collect": "Iterator::collect", "count": "Iterator::count", "fold": "Iterator::fold", "for_each": "Iterator::for_each", "sum": "Iterator::sum",
	"sort_by": "slice::sort_by", "catch_unwind": "std::panic::catch_unwind", "map": "Option::map", "unwrap_or_else": "Option::unwrap_or_else",
}

func rustStdEntry(text string) (string, bool) {
	m := rustStdCallbackRe.FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	entry, ok := rustStdEntries[m[1]]
	return entry, ok
}

// rustDropEndRe matches the text from the site of a `Drop::drop` that drop glue calls (checked on the toolchain, also while a
// panic unwinds): the frame above the glue is the fixture function at the end of the scope that owned the value, with no std
// frame between (no `via`). The site is the closing `}` of the block or function (locals, parameters, fields, and the
// temporaries of an `if let` condition, which end at the `}` of the then block), or the `;` that ends the statement
// whose temporary it is. The temporary of the tail expression of a block (no `;`) ends at the last character of the expression,
// which is the last one on its line. The cause is that end, which is the site: `stmt` is the site. The call has no
// `via` (the caller is the fixture), so no `via_syntax` is written (the writer writes it with `via` only): the kind and the position tell it.
var rustDropEndRe = regexp.MustCompile(`^(?:[};]|\S$)`)

// rustCoreMemUseRe matches a `use` that brings `core`'s module `mem` into scope (`use core::mem;`, `use core::{mem, ..}`,
// `use core::mem::{self, ..}`): a `mem::drop(x)` in its module is core's. `use core::mem::swap;` does not bring `mem`.
var rustCoreMemUseRe = regexp.MustCompile(`(?m)^\s*use\s+(?:::)?core::(?:mem\s*;|mem::\{[^}]*\bself\b|\{[^}]*\bmem\s*[,}])`)

// rustCoreDropUseRe matches a `use` that brings `core`'s function `drop` into scope (`use core::mem::drop;`, `use core::mem::{.., drop}`,
// `use core::{.., mem::drop}`): a bare `drop(x)` in its module is core's, not the prelude's. `use core::mem;` leaves bare `drop` the prelude's.
var rustCoreDropUseRe = regexp.MustCompile(`(?m)^\s*use\s+(?:::)?core::(?:mem::(?:drop\b|\{[^}]*\bdrop\b)|\{[^}]*\bmem::drop\b)`)

var rustModOpenRe = regexp.MustCompile(`\bmod\s+\w+\s*$`)

// rustModuleText is the text of the innermost `mod name { .. }` of src that holds the offset off (the whole source at the top level),
// with the bodies of the modules nested in it blanked out: a `use` is read in the module it is written in. The limits: a `use` inside a
// function body counts for its module, and `use super::*` / `pub use` re-exports are not followed. Comments, strings (raw ones too) and char literals are skipped when matching braces.
func rustModuleText(src string, off int) string {
	type span struct{ start, end int }
	var mods []span
	srcB := []byte(src)
	var stack []int // the start of each open block, -1 for a block that is no module
	for i := 0; i < len(src); i++ {
		switch c := src[i]; {
		case strings.HasPrefix(src[i:], "//"):
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case strings.HasPrefix(src[i:], "/*"):
			if k := strings.Index(src[i+2:], "*/"); k >= 0 {
				i += k + 3
			} else {
				i = len(src)
			}
		case c == '"' || c == '\'' || c == 'r':
			if n := gen.SkipRustLiteral(srcB, i); n > i {
				i = n - 1
			}
		case c == '{':
			start := -1
			if ls := strings.LastIndexByte(src[:i], '\n') + 1; rustModOpenRe.MatchString(src[ls:i]) {
				start = i + 1
			}
			stack = append(stack, start)
		case c == '}' && len(stack) > 0:
			if st := stack[len(stack)-1]; st >= 0 {
				mods = append(mods, span{st, i})
			}
			stack = stack[:len(stack)-1]
		}
	}
	in := span{0, len(src)}
	for _, m := range mods {
		if m.start <= off && off < m.end && m.end-m.start < in.end-in.start {
			in = m
		}
	}
	b := []byte(src[in.start:in.end])
	for _, m := range mods {
		if m.start > in.start && m.end <= in.end {
			for i := m.start - in.start; i < m.end-in.start; i++ {
				if b[i] != '\n' {
					b[i] = ' '
				}
			}
		}
	}
	return string(b)
}

// rustDropEntry is the path of std's `drop` as the source spells it at the site (offset off of src): `core::mem::drop(x)` and
// `::core::mem::drop(x)` are `core::mem::drop`; `mem::drop(x)` is when its module has a `use core::mem..` that brings `mem` (rustCoreMemUseRe), and a
// bare `drop(x)` is only when its module has a `use` of `core::mem::drop` (rustCoreDropUseRe); otherwise (the prelude's `drop(x)`, `std::mem::drop(x)`) it is `std::mem::drop`.
func rustDropEntry(src string, off int, text string) string {
	t := strings.TrimPrefix(text, "::")
	switch {
	case strings.HasPrefix(t, "core::"):
		return "core::mem::drop"
	case strings.HasPrefix(t, "std::"):
	case strings.HasPrefix(t, "mem::"):
		if rustCoreMemUseRe.MatchString(rustModuleText(src, off)) {
			return "core::mem::drop"
		}
	case rustCoreDropUseRe.MatchString(rustModuleText(src, off)):
		return "core::mem::drop"
	}
	return "std::mem::drop"
}

// rustSiteOffset is the byte offset in the source of the 1-based line and column (lines is the source split at \n).
func rustSiteOffset(lines []string, line, col int) int {
	off := col - 1
	for _, l := range lines[:line-1] {
		off += len(l) + 1
	}
	return off
}

// rustDropAssignRe matches the text from the site of the `Drop::drop` of the old value of an assignment `place = new`
// (checked on the toolchain): the site is the start of the assignment, the place (a variable or a field of one), and the
// cause is the same position. Only `=` is read: `==` is a comparison and a compound assignment has an operator before the `=`.
var rustDropAssignRe = regexp.MustCompile(`^\w+(?:\.\w+)*\s*=[^=]`)

// rustDropCallRe matches the text from the site of an explicit drop: `drop(x)` of the prelude, or the path of std's
// `mem::drop`. The value goes into std's function, which ends its scope: `via: "std"`, and the source calls an API, so the
// call has a `via_entry` (the path std documents) and no `via_syntax`. The frames of std are never read for it.
var rustDropCallRe = regexp.MustCompile(`^(?:::)?(?:(?:std|core)::)?(?:mem::)?drop\s*\(`)

// rustTryRe matches the text from the site of a `?`: the operand, which ends in `?`. The `From::from` call of `?` on a Result
// is made from std's `FromResidual::from_residual`, which the operator calls (checked on the toolchain), so it is `via: "std"`
// with `via_syntax: "try-operator"`: the source calls no API for it. The site the backtrace gives is the start of the operand, `step()?`. The cause is the `?` itself, so stmt is its column. Only an
// impl written in the fixture is a callee the probe sees: std's own conversions (the identity `From<T> for T`) are no edges.
var rustTryRe = regexp.MustCompile(`^[^?;{}"]*\?`)

// rustTryStmtRe matches the text from the site to the end of its statement (or block, or string), where a second `?` is a nested one.
var rustTryStmtRe = regexp.MustCompile(`^[^;{}"]*`)

// rustMacroInvocationRe matches the text from the site of a `macro-expansion` call: the path of the macro, `!`, and an opening delimiter. The
// source writes no call there, and the cause is the invocation itself, so stmt is the site; there is no `via` (the frames of the expansion are the fixture's).
// Only a macro of the fixture is read this way: a macro of std (`vec![`, `println!(`) is a trap row of its own, and its call is made from std.
var rustMacroInvocationRe = regexp.MustCompile(`^(?:\w+::)*\w+!\s*[(\[{]`)

// rustProcDeriveHeadRe matches the text in front of a name in a `#[derive(A, B)]` list, and rustProcDeriveNameRe the name at the site. The code that a
// procedural derive returns is made from text, so its tokens have the span of the call site and the backtrace puts its calls at the macro's name in the
// list (checked on the toolchain); the source writes no call there. The cause is the derive, which is the site. Which derive of the list is not read from the
// source: a list with two macros that generate calls is not told apart by this kind.
var (
	rustProcDeriveHeadRe = regexp.MustCompile(`#\[derive\([\w:, ]*$`)
	rustProcDeriveNameRe = regexp.MustCompile(`^\w+\s*[,)]`)
)

// rustMacroRe matches a std macro at the site of an implicit call that the macro makes (§2.6): the backtrace gives the start of
// the invocation (`println!`, or `std::println!`), the cause and the site at once. Group 1 is the macro's name.
var rustMacroRe = regexp.MustCompile(`^(?:std::)?(\w+)!`)

// rustMacro is the name of the macro invocation at the start of the text, or "".
func rustMacro(text string) string {
	if m := rustMacroRe.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// rustFmtMacros are the std macros that format through the `Display::fmt` / `Debug::fmt` of a fixture type. `assert_eq!` and
// `assert_ne!` format both sides on a difference; `assert!` and `panic!` format their message; `dbg!` formats the value.
var rustFmtMacros = map[string]bool{"print": true, "println": true, "eprint": true, "eprintln": true, "format": true, "write": true,
	"writeln": true, "panic": true, "dbg": true, "assert": true, "assert_eq": true, "assert_ne": true}

// The thread traps (§2.7) call `std::thread::spawn` and `std::thread::scope`; the take's copy calls the harness wrappers
// instead (harness/wrap). The wrapper records the spawn site, since a child's backtrace ends in std's thread entry: the child's
// first call has `via: std` and the site is the start of the path or method name, `std::thread::spawn(child)` of
// `std::thread::spawn(child)` or `spawn(child)` of `s.spawn(child)`, where `s` is the scope handle.
var (
	rustSpawnRe  = regexp.MustCompile(`^(?:std::thread::)?spawn\s*\(`)
	rustScopedRe = regexp.MustCompile(`\w\.$`)
	rustScopeRe  = regexp.MustCompile(`^(?:std::thread::)?scope\s*\(`)
)

// rustForHeaderRe matches the text in front of the iterable of a `for` loop on its line.
var rustForHeaderRe = regexp.MustCompile(`\bfor\b[^;{}]*\bin\s+$`)

func rustCalleeIs(e Edge, name string) bool {
	n, ok := rustCalleeName(e.Callee)
	return ok && n == name
}

// rustCallRe returns the regexp of the call of a callee named name at the start of the text of a
// site: `name(`, `name::<T>(`, with the path of a call written in full in front of it. The column
// the backtrace gives is the start of the callee's name (see the header of harness/rt/rust/src/rt.rs), which for a path
// call may be the start of the path, and for a qualified path (`<Dog as Named>::name(`) the `<`. The type of a qualified path and the
// arguments of a turbofish may have parentheses (`<(A, B) as Trait>::f(`, `f::<(A, B)>(`); they are read up to the `>` that is followed by `::` or `(`.
func rustCallRe(name string) *regexp.Regexp {
	return regexp.MustCompile(`^(?:(?:\w+|<[^;{}]*?>)::)*` + regexp.QuoteMeta(name) + `\s*(?:::<[^;{}]*?>)?\s*\(`)
}

// rustFnPointerCall tells whether the text at a site is a call `f(` through a variable that an earlier line of the fixture binds
// to the callee (`let f: fn(i32) -> i32 = name;`, or a later `f = name;`: a pointer that holds either of two functions has an edge to each) or that is a parameter of the enclosing function.
// The call is written in the source as a call (explicit, §2.6); that the variable is the function item is read from its `let`, so a
// call that the source does not show as one (`for x in make()`) is not taken for it. The limits: the `let` form is tied to the callee by
// name, but a parameter is not (the function it holds is what the caller passes, which this function alone does not show), so the
// call of a parameter is explicit whatever its callee is; and the parameter is looked for in the signature of the nearest `fn`
// above the site, which may span several lines (up to its `{` or `;`), so a closure or nested fn between the two is read as the enclosing one.
func rustFnPointerCall(before []string, text, name string) bool {
	m := rustFnPtrCallRe.FindStringSubmatch(text)
	if m == nil {
		return false
	}
	bind := regexp.MustCompile(`(?:\blet\s+(?:mut\s+)?|^\s*)` + m[1] + `\b[^=;]*=\s*(?:if\b[^;]*?\{\s*(?:\w+::)*` + regexp.QuoteMeta(name) + `\s*\}|(?:\w+::)*` + regexp.QuoteMeta(name) + `\s*;)`)
	start := regexp.MustCompile(`^\s*let\s+(?:mut\s+)?` + m[1] + `\b`)
	for i, l := range before {
		if bind.MatchString(l) {
			return true
		}
		if start.MatchString(l) && !strings.Contains(l, ";") { // a binding written over several lines: read it as one statement, up to its `;`
			stmt := l
			for k := i + 1; k < len(before) && !strings.Contains(stmt, ";"); k++ {
				stmt += "\n" + before[k]
			}
			if bind.MatchString(stmt) {
				return true
			}
		}
	}
	param := regexp.MustCompile(`[(,]\s*(?:mut\s+)?` + m[1] + `\s*:`)
	for i := len(before) - 1; i >= 0; i-- {
		if rustFnLineRe.MatchString(before[i]) {
			sig := ""
			for k := i; k < len(before); k++ {
				sig += before[k] + "\n"
				if strings.ContainsAny(before[k], "{;") {
					break
				}
			}
			return param.MatchString(sig)
		}
	}
	return false
}

// rustUseAliasCall tells whether the text at a site is a call `alias(` of a name that an earlier line of the fixture brings in with
// `use path::name as alias;`: the source writes the alias, the backtrace has the function's own name.
func rustUseAliasCall(before []string, text, name string) bool {
	m := rustFnPtrCallRe.FindStringSubmatch(text)
	if m == nil {
		return false
	}
	bind := regexp.MustCompile(`^\s*use\s+(?:\w+::)*` + regexp.QuoteMeta(name) + `\s+as\s+` + m[1] + `\s*;`)
	for _, l := range before {
		if bind.MatchString(l) {
			return true
		}
	}
	return false
}

var rustFnLineRe = regexp.MustCompile(`\bfn\s+\w+`)

var rustFnPtrCallRe = regexp.MustCompile(`^(\w+)\s*\(`)

// rustClosureBindRe matches a `let` that binds a variable (group 1) to a closure: the `|` that starts the closure is group 2.
var rustClosureBindRe = regexp.MustCompile(`\blet\s+(?:mut\s+)?(\w+)\b[^=;]*=\s*(?:move\s+)?(\|)`)

// rustClosureCall tells whether the text at a site is a call `f(` of the closure that an earlier line binds to the variable:
// `let mut f = move |x| {`. The call is written in the source as a call (explicit, §2.6) and the closure has no name to look for
// (its id is `fixture.rs:L:C closure`, the position of its first `|`), so the binding is what ties the variable to the callee, as for a
// function pointer: the `|` of the binding has to be at the position of the callee id, so a variable that is shadowed or bound to
// another closure is not taken for this one. A closure that std calls is reached through `via: "std"` and never takes this path.
func rustClosureCall(files map[string][]string, site, pre, text string, e Edge) bool {
	m := rustFnPtrCallRe.FindStringSubmatch(text)
	iife := rustClosureIIFERe.FindStringSubmatchIndex(text)
	cm := rustClosureIDRe.FindStringSubmatch(e.Callee)
	if (m == nil && iife == nil) || cm == nil {
		return false
	}
	file := cm[1]
	l, _ := strconv.Atoi(cm[2])
	c, _ := strconv.Atoi(cm[3])
	lines := files[file]
	if l < 1 || l > len(lines) {
		return false
	}
	if iife != nil { // `(|x| ..)(arg)`: the closure is written where it is called, so its first `|` is in the site's text
		return file == site && l == e.Line && utf8.RuneCountInString(pre)+utf8.RuneCountInString(text[:iife[2]])+1 == c
	}
	// the closure is bound to the variable in its own file, which is not always the site's (a context in another file) nor above it
	b := rustClosureBindRe.FindStringSubmatchIndex(lines[l-1])
	return b != nil && lines[l-1][b[2]:b[3]] == m[1] && utf8.RuneCountInString(lines[l-1][:b[4]])+1 == c
}

// rustClosureIDRe is the id of a closure: its file, and the line and column of its first `|`. rustClosureIIFERe matches the text of a closure that is called where it is written.
var (
	rustClosureIDRe   = regexp.MustCompile(`^(.+):(\d+):(\d+) closure$`)
	rustClosureIIFERe = regexp.MustCompile(`^\(\s*(?:move\s+)?(\|)`)
)

var rustAsmRe = regexp.MustCompile(`^asm!\(`)

// rustAsmSymRe is a `sym` operand; group 1 is the last segment of its path.
var rustAsmSymRe = regexp.MustCompile(`\bsym\s+(?:\w+::)*(\w+)\b`)

// rustAsmSym reports whether the `asm!` that starts at lines[i] (one operand per line, closed by a line that is `)` and a `;`) has a `sym name` operand.
func rustAsmSym(lines []string, i int, name string) bool {
	for ; i < len(lines); i++ {
		for _, m := range rustAsmSymRe.FindAllStringSubmatch(lines[i], -1) {
			if m[1] == name {
				return true
			}
		}
		if strings.HasPrefix(strings.TrimSpace(lines[i]), ");") {
			return false
		}
	}
	return false
}

var rustNameRe = regexp.MustCompile(`^\w+(?:::\w+)*$`)

// rustCalleeName is the name written at a call of the callee id "fixture.rs:L:C name": the last
// path segment. A callee that is no plain name (a closure) has none, and is never explicit.
func rustCalleeName(callee string) (string, bool) {
	n := callee[strings.LastIndex(callee, " ")+1:]
	if !rustNameRe.MatchString(n) {
		return "", false
	}
	return n[strings.LastIndex(n, ":")+1:], true
}

// ResolveRust classifies the observed edges (§2.3, checked both ways), as ResolveDart does. An
// edge is explicit when it has no via and the source at its position is a call of its callee. Every
// other edge is implicit: exactly one kind listed in the row must claim the source at its position;
// a listed kind that no edge uses fails.
func ResolveRust(src []byte, kinds []string, edges []Edge) ([]Resolved, error) {
	return ResolveRustFiles(map[string][]byte{"fixture.rs": src}, "fixture.rs", kinds, edges)
}

// ResolveRustFiles is ResolveRust for a fixture of several files (the combos set): srcs are the sources by path, and an edge's site is
// in srcs[e.File], or in srcs[main] when it has no File.
func ResolveRustFiles(srcs map[string][]byte, main string, kinds []string, edges []Edge) ([]Resolved, error) {
	for _, k := range kinds {
		if rustConstructs[k] == nil {
			return nil, fmt.Errorf("implicit_calls: unknown kind %q", k)
		}
	}
	all := map[string][]string{}
	for f, b := range srcs {
		all[f] = strings.Split(string(b), "\n")
	}
	var out []Resolved
	used := map[string]bool{}
	for _, e := range edges {
		file := e.File
		if file == "" {
			file = main
		}
		src, lines := srcs[file], all[file]
		if src == nil {
			return nil, fmt.Errorf("%s: no source of %s", e.Callee, file)
		}
		at := fmt.Sprintf("%s (site %s:%d:%d)", e.Callee, file, e.Line, e.Col)
		if e.Line < 1 || e.Line > len(lines) || e.Col < 1 || e.Col > len(lines[e.Line-1])+1 {
			return nil, fmt.Errorf("%s: the site is outside the fixture", at)
		}
		pre, text := lines[e.Line-1][:e.Col-1], lines[e.Line-1][e.Col-1:]
		r := Resolved{Edge: e}
		name, named := rustCalleeName(e.Callee)
		sym := e.Via == "" && named && slices.Contains(kinds, "extern-symbol") && rustNoMangleAt(all, e.Callee) && rustCallRe(name).MatchString(text)
		if sym || e.Via != "" || !named || !(rustCallRe(name).MatchString(text) || rustFnPointerCall(lines[:e.Line-1], text, name) || rustClosureCall(all, file, pre, text, e) || rustUseAliasCall(lines[:e.Line-1], text, name)) {
			r.Implicit = true
			var ks []string
			for _, k := range kinds {
				if rustConstructs[k](pre, text, e) || k == "extern-symbol" && sym {
					ks = append(ks, k)
				}
			}
			if len(ks) != 1 {
				return nil, fmt.Errorf("%s: an observed implicit call that %d of the implicit_calls kinds %v claim, need exactly one", at, len(ks), kinds)
			}
			r.Kind = ks[0]
			if strings.HasPrefix(r.Kind, "for-") { // the cause is the loop: its `for` keyword, which the header regexp found in front of the site
				r.Stmt, r.StmtCol = e.Line, strings.LastIndex(pre[:strings.LastIndex(pre, " in ")], "for")+1
			}
			if r.Kind == "extern-symbol" { // the cause is the call, which is the site
				r.Stmt, r.StmtCol = e.Line, e.Col
			}
			if r.Kind == "asm-call" { // the cause is the asm block, which is the site; the call is in its template, and the `sym` operand names the callee
				if !rustAsmSym(lines, e.Line-1, name) {
					return nil, fmt.Errorf("%s: no `sym %s` operand in the asm! block at the site", at, name)
				}
				r.Stmt, r.StmtCol = e.Line, e.Col
			}
			if r.Kind == "try-from" { // the cause is the `?` that ends the operand starting at the site
				if strings.Count(rustTryStmtRe.FindString(text), "?") > 1 {
					return nil, fmt.Errorf("%s: a nested `?` in the operand is not supported: the take would give the inner `?` as stmt", at)
				}
				r.Stmt, r.StmtCol = e.Line, e.Col+len(rustTryRe.FindString(text))-1
			}
			if o, ok := rustOpKinds[r.Kind]; ok { // the cause is the operator that follows the left operand at the site
				r.Stmt, r.StmtCol, r.ViaSyntax = e.Line, e.Col+o.re.FindStringSubmatchIndex(text)[2], o.syntax
			}
			switch r.Kind {
			case "fmt", "clone", "macro-eq", "macro-expansion", "proc-macro-derive": // the cause is the macro invocation, which is the site; std documents the macro by its path
				r.Stmt, r.StmtCol = e.Line, e.Col
				if e.Via == "std" {
					r.ViaEntry = "std::" + rustMacro(text)
				}
			}
			switch r.Kind { // the cause is the spawn, which is the site; the entry is the std function the wrapper stands for
			case "thread-spawn":
				r.Stmt, r.StmtCol, r.ViaEntry = e.Line, e.Col, "std::thread::spawn"
			case "thread-scope":
				r.Stmt, r.StmtCol, r.ViaEntry = e.Line, e.Col, "std::thread::scope"
			}
			if r.Kind == "derive" { // the cause is the trait in the derive attribute above the type
				tr := rustDeriveTraits[name]
				if e.Via == "std" {
					r.Stmt, r.StmtCol, r.ViaSyntax = e.Line, e.Col, "derive"
				} else if l, c, ok := rustDeriveStmt(lines, e.Line, tr); ok {
					r.Stmt, r.StmtCol = l, c
				} else {
					return nil, fmt.Errorf("%s: no #[derive(%s)] above the type of the field at the site", at, tr)
				}
			}
			if r.Kind == "std-callback" { // the source calls the std function at the site: via_entry, no via_syntax
				r.ViaEntry, _ = rustStdEntry(text)
			}
			if r.Kind == "alloc" || r.Kind == "dealloc" { // the cause is the call of std at the site (`Box::new(..)`, `drop(..)`), which std documents by its path
				r.Stmt, r.StmtCol = e.Line, e.Col
				r.ViaEntry = "std::boxed::Box::new"
				if r.Kind == "dealloc" {
					r.ViaEntry = rustDropEntry(string(src), rustSiteOffset(lines, e.Line, e.Col), text)
				}
			}
			if r.Kind == "drop" { // the cause is the end of the scope or statement, which is the site
				r.Stmt, r.StmtCol = e.Line, e.Col
				if e.Via == "std" {
					r.ViaEntry = rustDropEntry(string(src), rustSiteOffset(lines, e.Line, e.Col), text)
				}
			}
			switch r.Kind {
			case "for-iter-callback":
				r.ViaSyntax = "for-iteration"
			case "try-from":
				r.ViaSyntax = "try-operator"
			}
			used[r.Kind] = true
		}
		out = append(out, r)
	}
	var missing []string
	for _, k := range kinds {
		if !used[k] {
			missing = append(missing, k)
		}
	}
	if sort.Strings(missing); len(missing) > 0 {
		return out, &NotObservedError{Kinds: missing}
	}
	return out, nil
}

// rustAllowedLints are the lints that a fixture needs on purpose, by the id of the fixture (the directory in fixtures/rust), each
// with its reason. Every other warning of rustc fails the build: a fixture that warns binds a name it never uses, or has a branch
// that cannot run, and that is a mistake of the template.
var rustAllowedLints = map[string][]struct{ Lint, Reason string }{
	"conditional-compilation-cfgselect--item":       {{"unreachable_cfg_select_predicates", "the row is the arm order of cfg_select!: the arms after the first true one are never reached, and that is what it shows"}},
	"conditional-compilation-cfgselect--expression": {{"unreachable_cfg_select_predicates", "the row is the arm order of cfg_select!: the arms after the first true one are never reached, and that is what it shows"}},
	"patterns-groupedpattern":                       {{"unused_parens", "the row is about the parentheses of a grouped pattern, and `Some((n))` is the one that groups a plain binding"}},
}

// rustFlags is the RUSTFLAGS of the build of a fixture: warnings are errors, except the lints listed for it.
func rustFlags(id string) string {
	flags := "-D warnings"
	for _, l := range rustAllowedLints[strings.TrimSuffix(id, retDir)] { // the return crate of an async fixture (G18) has the lints of its base
		flags += " -A " + l.Lint
	}
	return flags
}

// rustBuild builds the fixture with its fixture.rs replaced by the wrapped copy. The copy stands in a
// temporary tree with the layout of the repository, so that the driver's relative path to the
// runtime holds: the committed files of the fixture directory, the wrapped fixture.rs and a link to harness/.
// Every fixture has its own target directory, so that the builds of several fixtures run at once
// without waiting for each other's lock on a shared one.
func rustBuild(root, id, tmp string, wrapped []byte) (string, error) {
	return rustBuildIn(filepath.Join("fixtures", "rust"), root, id, tmp, wrapped, nil)
}

// rustBuildExtra builds a fixture of the combos set: its files are in combos/rust/fixtures/<id>, and extra are its other wrapped files by
// path (a module file, the library crate `ext/`). It is built in the layout of a fixture of fixtures/rust, whatever it is committed under.
func rustBuildExtra(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	return rustBuildIn(filepath.Join("combos", "rust", "fixtures"), root, id, tmp, wrapped, extra)
}

// rustExtras lists the .rs files of a combo fixture's directory besides fixture.rs and the driver main.rs, as paths below it.
func rustExtras(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if rel, e := filepath.Rel(dir, p); err == nil && e == nil && !d.IsDir() && strings.HasSuffix(rel, ".rs") && rel != "fixture.rs" && rel != "main.rs" {
			out = append(out, filepath.ToSlash(rel))
		}
		return err
	})
	return out, err
}

// rustRtCrate is the name of the runtime as a library crate (harness/rt/rust): a fixture whose Cargo.toml depends on it shares one
// runtime, and one thread-local state, with the crates it brings (`ext/`).
const rustRtCrate = "rivus-bench-rt"

// rustBuildIn is rustBuild for the fixture in dir0/<id> of the repository.
func rustBuildIn(dir0, root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	dir := filepath.Join(tmp, id+".src")
	fx := filepath.Join(dir, "fixtures", "rust", id)
	if err := os.MkdirAll(fx, 0o755); err != nil {
		return "", err
	}
	// everything in the fixture directory but fixture.rs: Cargo.toml, main.rs and the crates that it brings, when it has any (gen.rustCrateDirs)
	src := filepath.Join(root, dir0, id)
	cargoToml, err := os.ReadFile(filepath.Join(src, "Cargo.toml"))
	if err != nil {
		return "", err
	}
	err = filepath.WalkDir(src, func(path string, e os.DirEntry, err error) error {
		rel, rerr := filepath.Rel(src, path)
		if err != nil || rerr != nil || rel == "fixture.rs" {
			return err
		}
		if e.IsDir() {
			return os.MkdirAll(filepath.Join(fx, rel), 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(fx, rel), b, 0o644)
	})
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(fx, "fixture.rs"), wrapped, 0o644); err != nil {
		return "", err
	}
	var files []string
	for rel, b := range extra {
		files = append(files, rel)
		if err := os.MkdirAll(filepath.Dir(filepath.Join(fx, rel)), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(fx, rel), b, 0o644); err != nil {
			return "", err
		}
	}
	sort.Strings(files)
	if err := rustFlowMain(filepath.Join(fx, "main.rs"), wrapped, files, bytes.Contains(cargoToml, []byte(rustRtCrate))); err != nil {
		return "", err
	}
	abs, err := filepath.Abs(filepath.Join(root, "harness"))
	if err != nil {
		return "", err
	}
	if err := os.Symlink(abs, filepath.Join(dir, "harness")); err != nil {
		return "", err
	}
	if err := rustToolchain(abs); err != nil {
		return "", err
	}
	target := filepath.Join(tmp, id+".target")
	linkEnv, err := rustLinkEnv(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	var cmd *exec.Cmd
	withCargo := bytes.Contains(cargoToml, []byte("[dependencies]"))
	if !withCargo {
		if err := rustCheckManifest(cargoToml, id); err != nil {
			return "", fmt.Errorf("fixture %s: Cargo.toml: %w", id, err)
		}
	}
	if withCargo {
		cmd = exec.Command("cargo", "build", "--offline", "--quiet", "--manifest-path", filepath.Join(fx, "Cargo.toml"))
		cmd.Env = rustBuildEnv(append(os.Environ(), linkEnv...), target, id)
	} else {
		// No dependency: rustc directly, with what cargo gives for the committed [profile.dev] (rustcArgs).
		if err := os.MkdirAll(filepath.Join(target, "debug"), 0o755); err != nil {
			return "", err
		}
		cmd = exec.Command("rustc", rustcArgs(id, filepath.Join(fx, "main.rs"), filepath.Join(target, "debug", id))...)
		cmd.Env = append(os.Environ(), linkEnv...)
	}
	cmd.Dir = filepath.Dir(abs) // the repository: its rust-toolchain.toml says which toolchain builds
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stderr, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, stderr.Bytes())
	}
	return filepath.Join(target, "debug", id), nil
}

// rustManifestKeys are the sections and keys of the Cargo.toml of a fixture that is built by rustc directly (no `[dependencies]`) that
// rustcArgs mirrors, with the value where it matters: the [profile.dev] keys are the flags of rustcArgs, `edition` is its --edition, the package name is its
// --crate-name and the [[bin]] path is its main.rs. An empty value is not compared.
var rustManifestKeys = map[string]map[string]string{
	"package":     {"name": "", "version": "", "edition": `"2024"`, "publish": ""},
	"[bin]":       {"name": "", "path": `"main.rs"`},
	"profile.dev": {"opt-level": "0", "debug": "1", "incremental": "false", "panic": `"unwind"`},
}

// rustCheckManifest fails on a section or key of the Cargo.toml that rustcArgs does not mirror, or a value it does not use: the
// take picks rustc when there is no `[dependencies]`, and a manifest that asks for more (`[lints]`, `[features]`, `lto`, `opt-level = 1`, ..)
// would be built differently by cargo than by the take, without a failure. Line based: the manifests are generated, one `key = value` per line.
func rustCheckManifest(toml []byte, id string) error {
	sec := ""
	for _, line := range strings.Split(string(toml), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "["):
			sec = strings.Trim(line, "[]")
			if line == "[[bin]]" {
				sec = "[bin]"
			}
			if rustManifestKeys[sec] == nil || (sec != "[bin]" && strings.HasPrefix(line, "[[")) {
				return fmt.Errorf("the section %s is not mirrored by rustcArgs (a manifest with a dependency is built by cargo; any other section is not allowed)", line)
			}
		default:
			k, v, ok := strings.Cut(line, "=")
			k, v = strings.TrimSpace(k), strings.TrimSpace(v)
			want, known := rustManifestKeys[sec][k]
			switch {
			case !ok || !known:
				return fmt.Errorf("the key %q of [%s] is not mirrored by rustcArgs", line, sec)
			case want != "" && v != want:
				return fmt.Errorf("%s = %s in [%s]: rustcArgs builds with %s", k, v, sec, want)
			case sec == "package" && k == "name" && v != strconv.Quote(id):
				return fmt.Errorf("package name %s is not %q, which rustcArgs gives --crate-name", v, id)
			}
		}
	}
	return nil
}

// rustDebuginfo is the `-C debuginfo` of the build (see "Debug info of the build" above): the same as `debug = 1` of the fixtures' [profile.dev].
const rustDebuginfo = "1"

// rustcArgs is the command line of rustc for a fixture with no dependency: what cargo passes for its Cargo.toml (edition 2024, a bin
// crate named like the package with `_` for `-`, opt-level 0, debuginfo, debug assertions and overflow checks on, panic=unwind) and the warnings of rustFlags.
func rustcArgs(id, main, out string) []string {
	args := []string{"--edition=2024", "--crate-type=bin", "--crate-name=" + strings.ReplaceAll(id, "-", "_"),
		"-C", "opt-level=0", "-C", "debuginfo=" + rustDebuginfo, "-C", "debug-assertions=on", "-C", "overflow-checks=on",
		"-C", "panic=unwind", "--color=never", "-o", out}
	if runtime.GOOS == "darwin" {
		// rustc's default on macOS is `packed` (dsymutil, which the sandbox cannot run); cargo's dev profile uses `unpacked`
		args = append(args, "-C", "split-debuginfo=unpacked")
	}
	args = append(args, strings.Fields(rustFlags(id))...)
	return append(args, main)
}

// rustBuildEnv is the environment of the build of a fixture: env with the target directory and the RUSTFLAGS of the fixture. Cargo
// reads CARGO_ENCODED_RUSTFLAGS before RUSTFLAGS, so one from the caller's environment is dropped: it could turn the checks
// off (`-C overflow-checks=off`) or the warnings into non-errors without the take noticing.
func rustBuildEnv(env []string, target, id string) []string {
	var out []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, "CARGO_ENCODED_RUSTFLAGS=") && !strings.HasPrefix(kv, "RUSTFLAGS=") {
			out = append(out, kv)
		}
	}
	return append(out, "CARGO_TARGET_DIR="+target, "CARGO_TERM_COLOR=never", "RUSTFLAGS="+rustFlags(id))
}

var (
	toolchainOnce sync.Once
	toolchainErr  error
)

// rustToolchain runs `rustc --version` once, in the repository, before any build: the first use of
// a toolchain that rustup has to install (rust-toolchain.toml) must not happen in several builds at once, which
// conflict over the files of the component.
func rustToolchain(abs string) error {
	toolchainOnce.Do(func() {
		cmd := exec.Command("rustc", "--version")
		cmd.Dir = filepath.Dir(abs)
		if b, err := cmd.CombinedOutput(); err != nil {
			toolchainErr = fmt.Errorf("rustc --version: %w\n%s", err, b)
		}
	})
	return toolchainErr
}

var rustVariantRe = regexp.MustCompile(`(?m)^pub fn (flow_\w+|ctrl_\d+(?:_\w+)?)\(\) \{$`)

// rustModRtRe is the `mod rt;` of a fixture's main.rs: the runtime as a module of the crate.
var rustModRtRe = regexp.MustCompile(`#\[path = "[^"]*/rt\.rs"\]\n(?:#\[allow\(dead_code\)\]\n)?mod rt;`)

// rustFlowMain gives the driver of the take's copy the value-flow variants of the fixture (§4.2): its `rt::driver` call
// becomes `rt::driver_flows` with the list of the variants. The committed main.rs is not changed.
//
// files are the other files of a combo fixture (the driver then knows them: rt::driver_flows_in). shared makes the runtime the library
// crate (`pub use rivus_bench_rt::rt;`) in place of the module, so that `ext/` and the fixture have one runtime between them.
func rustFlowMain(path string, fixture []byte, files []string, shared bool) error {
	var vs []string
	for _, m := range rustVariantRe.FindAllSubmatch(fixture, -1) {
		vs = append(vs, fmt.Sprintf("(%q, &fixture::%s)", m[1], m[1]))
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if shared {
		if !rustModRtRe.Match(b) {
			return fmt.Errorf("main.rs: the `mod rt;` of the runtime is not there")
		}
		b = rustModRtRe.ReplaceAll(b, []byte("pub use rivus_bench_rt::rt;"))
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return err
		}
	}
	if len(vs) == 0 {
		return nil
	}
	const call = `rt::driver(&args, "fixture.rs", &fixture::fixture)`
	if !bytes.Contains(b, []byte(call)) {
		return fmt.Errorf("main.rs: the driver call %s is not there", call)
	}
	drv := `rt::driver_flows(&args, "fixture.rs", `
	if len(files) > 0 {
		var qs []string
		for _, f := range files {
			qs = append(qs, strconv.Quote(f))
		}
		drv = `rt::driver_flows_in(&args, "fixture.rs", &[` + strings.Join(qs, ", ") + `], `
	}
	b = bytes.Replace(b, []byte(call), []byte(drv+`&fixture::fixture, &[`+strings.Join(vs, ", ")+`])`), 1)
	return os.WriteFile(path, b, 0o644)
}

// rustFlows runs the value-flow variants of a built fixture with each source value (§4): the driver explores and
// prints the sink traces.
func rustFlows(bin string, sources []int, only string) (FlowObs, FlowStrObs, error) {
	if only != "" {
		return nil, nil, fmt.Errorf("flow check: the fresh-process mode is not implemented for Rust (no Rust row has fresh_process in its meaning entry)")
	}
	obs, strs, _, err := rustFlowsCalls(bin, sources, false)
	return obs, strs, err
}

// rustFlowCalls is rustFlows that also returns the call log of each variant (`--flow-calls`), over all its runs and source values.
func rustFlowCalls(bin string, sources []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
	return rustFlowsCalls(bin, sources, true)
}

func rustFlowsCalls(bin string, sources []int, calls bool) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
	var ss []string
	for _, v := range sources {
		ss = append(ss, strconv.Itoa(v))
	}
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), driveTimeout)
	defer cancel()
	args := []string{"--flows", strings.Join(ss, ",")}
	if calls {
		args = append(args, "--flow-calls")
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, nil, nil, fmt.Errorf("flow check: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var o struct {
		Flows   FlowObs              `json:"flows"`
		Strings FlowStrObs           `json:"strings"`
		Calls   map[string][]rt.Call `json:"calls"`
	}
	out := bytes.TrimRight(stdout.Bytes(), "\n")
	if err := json.Unmarshal(out[bytes.LastIndexByte(out, '\n')+1:], &o); err != nil {
		return nil, nil, nil, fmt.Errorf("flow check output: %w", err)
	}
	return o.Flows, o.Strings, o.Calls, nil
}

func rustRun(bin, _ string, fresh bool) ([]rt.Run, error) {
	if !fresh {
		return drive(bin)
	}
	return Walk(func(p []bool) (rt.Run, error) {
		rs, err := drive(bin, "--seq", rt.FormatSeq(p))
		if err != nil || len(rs) != 1 {
			return rt.Run{}, fmt.Errorf("--seq %q: %v (%d runs)", rt.FormatSeq(p), err, len(rs))
		}
		return rs[0], nil
	})
}

var (
	rustProbeRe = regexp.MustCompile(`^\s*let _a = p\("([^"]*)"\);`)
	rustVerRe   = regexp.MustCompile(`^rustc (\d+\.\d+\.\d+\S*) \((\w+) (\d{4}-\d\d-\d\d)\)`)
)

// RustProjections is Projections for a Rust fixture (§2.4): a block whose first line is the probe
// `let _a = p("<id>");` is a function body.
func RustProjections(src []byte, runs []rt.Run) (map[string][]rt.CFGRun, error) {
	spans, err := braceFuncSpans("fixture.rs", src, rustProbeRe, gen.CodeRust)
	if err != nil {
		return nil, err
	}
	return project(spans, runs)
}

// rustMeta is truth/rust/_meta.json: the edition the fixtures are built with (the language
// version, §0.1), `rustc --version` without its platform and the source values of the flow check (§4).
func rustMeta(root string) ([]byte, error) {
	cmd := exec.Command("rustc", "--version")
	cmd.Dir = root // the toolchain the builds use (rustBuild)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("rustc --version: %w", err)
	}
	m := rustVerRe.FindSubmatch(out)
	if m == nil {
		return nil, fmt.Errorf("cannot read the version from %q", out)
	}
	oc := gen.RustOverflowChecks()
	if env := os.Getenv("CARGO_PROFILE_DEV_OVERFLOW_CHECKS"); env != "" {
		oc = env != "false"
	}
	if !oc {
		// The CFG of the overflowing rows is the one with checks on: turning them off
		// needs the committed _meta.json to say so.
		if old, err := os.ReadFile(filepath.Join(root, "truth", "rust", "_meta.json")); err != nil || !bytes.Contains(old, []byte(`"overflow_checks":false`)) {
			return nil, fmt.Errorf("the build profile turns overflow checks off, and truth/rust/_meta.json does not say \"overflow_checks\":false")
		}
	}
	return Canon(map[string]any{"asserts": nil, "edition": gen.RustEdition, "flow_sources": FlowSources, "k_loop_bound": gen.K, "lang": "rust", "lang_version": gen.RustEdition,
		"max_d": gen.MaxD, "overflow_checks": oc, "schema": 1, "toolchain": fmt.Sprintf("%s (%s %s)", m[1], m[2], m[3])})
}

var rustNoMangleRe = regexp.MustCompile(`^\s*#\[(?:unsafe\()?no_mangle\)?\]`)

// rustNoMangleAt says whether the definition that the callee id "fixture.rs:L:C name" names has a `#[no_mangle]` attribute
// (`#[unsafe(no_mangle)]` in edition 2024) in the lines above it, before the previous item: a call of it written through an
// `extern` declaration is resolved by the linker, by symbol, and is the kind `extern-symbol` (§2.6).
func rustNoMangleAt(files map[string][]string, callee string) bool {
	m := calleeAtRe.FindStringSubmatch(callee)
	if m == nil {
		return false
	}
	lines := files[m[1]]
	l, err := strconv.Atoi(m[2])
	if err != nil || l < 1 || l > len(lines) {
		return false
	}
	for i := l - 2; i >= 0 && i >= l-5; i-- {
		if rustNoMangleRe.MatchString(lines[i]) {
			return true
		}
		if !strings.HasPrefix(strings.TrimSpace(lines[i]), "#[") && !strings.HasPrefix(strings.TrimSpace(lines[i]), "pub extern") && !strings.HasPrefix(strings.TrimSpace(lines[i]), "extern") {
			return false
		}
	}
	return false
}
