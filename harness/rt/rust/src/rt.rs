// The runtime of the generated Rust fixtures and their driver (the flow of the take as a whole
// is the doc of the Go package harness/truth; this header is what is Rust's own). std only, no crates. It is one file that a fixture includes as `mod rt;`.
//
// The state is per thread (`thread_local!`) and lives for one run. A fixture that spawns a
// thread with `std::thread::spawn` and calls `t()` or `d()` there gets an error (outside a
// run), never a lost mark. The fixture calls std, and take-truth's copy calls the wrappers
// `spawn` and `scope` of this file in their place (harness/wrap, "Threads" below): the
// child gets a log of its own, which the joiner appends to its own at `join`.
//
// The driver writes one JSON document, the shape of the Go and Dart drivers:
//
//   {"mode":"explore"|"seq","runs":[{"acts":[..],"answered":[..],"calls":[..],"end":"return"|"panic","lines":[..],"marks":[..]}]}
//
// "lines" are the fixture lines of the t() calls, parallel to "marks". "calls" and "acts" come
// from the call probe p(), which reads std::backtrace::Backtrace; the frame
// parser and the attribution rules are in the second half of this file and are described below.
//
// d(). The state is per thread (thread_local!). The driver wraps each run in std::panic::catch_unwind (the
// panic hook is silenced, and installed by the driver, not by fixtures). The fixtures are compiled in debug
// (panic = "unwind", no inlining, debug info on) so that the probes see real frames.
//
// # The call probe: what the backtrace gives, and where it does not
//
// Checked with rustc 1.100.0, edition 2024; the committed truth is made on macOS and checked on CI
// (linux/amd64): the live tests of tests/probe.rs pass on Linux with the parser unchanged, and the truth taken
// there equals the one from macOS. Verdict: workable. std::backtrace::Backtrace::force_capture() gives the
// callee, the call site and the column on this toolchain. #[track_caller] is not used (it does not apply to
// the implicit calls). The runtime fails when it cannot attribute, never guesses. Tests: `cargo test` here
// (unit tests on texts captured from the toolchain in testdata/, and live tests in tests/probe.rs).
//
// How p() reads it. p(callee) captures Backtrace::force_capture() (no RUST_BACKTRACE involved:
// Backtrace::capture() is Disabled without it, force_capture is not), parses the Display text with
// parse_backtrace (the only place that reads text) and calls attribute:
//
//  1. Find the frame of p itself, by its symbol (<crate>::rt::p, from module_path!(); p is #[inline(never)]).
//     Frames above it are std's Backtrace::create internals and are dropped.
//  2. The next frame is the callee. It must be in the fixture file and have a line, else the run fails.
//  3. Walk up. The first frame in the fixture file is the site (line and column). Frames before it are glue
//     (skipped without `via`: core::ptr::drop_glue, drop_in_place, and <X as core::ops::function::Fn*>::call*
//     with an optional ::{shim:..}: fn items, closures, &F, Box<dyn Fn*>) or std (sets via: "std").
//  4. A frame of the runtime itself (module path of rt.rs followed by ::) before any fixture frame means the
//     driver called the callee (the entry): file "", line and column 0, no via.
//  5. No fixture and no driver frame, or a fixture frame with no line: error.
//
// An error is kept in the run and fails it at its end (like Go's runErr), not raised as a panic, because a
// fixture can catch_unwind its own panics and an attribution error must not look like one.
//
// Findings.
//
//   - The text is not a stable API, so the parser is strict. Shape: `  N: symbol` and, below it, `at
//     path:line:col` (precompiled std prints path:line with no column, and some frames such as ___rust_try
//     have no `at` line). Frame numbers must count up, an `at` line must follow a frame without a position,
//     and any other line is an error ("unknown backtrace line"). A toolchain bump that changes the shape
//     fails the run. testdata/*.txt is what the pinned toolchain captured, from testdata/capture_*.rs.txt (a
//     throwaway program whose p writes the text); after a bump they must be captured again. Another Linux
//     libc or architecture is not checked.
//   - Columns are available for the fixture's frames, with debug info (debuginfo=1, line tables, is enough; see
//     harness/truth/rust.go for the settings that fail). The column is the start of the call's callee name:
//     `direct();` gives the column of `direct`, and `v.sort_by(..)` gives the column of `sort_by` (not of `v`).
//     For `a + b` on a type with Add it is the column of the expression. Without debug info the symbols stay
//     but the positions do not, and attribute fails ("not called from a function of .. with a known
//     position"). On macOS the debug info of a binary built by plain `rustc -g` is packed by dsymutil; where
//     that cannot run (the cage sandbox) the positions were missing until -C split-debuginfo=unpacked was
//     given (cargo's default for the dev profile is unpacked and works).
//   - #[inline(always)] and release vs debug: the frame of an inlined function does not disappear: the debug
//     info describes inlined frames and Backtrace prints them, so #[inline(always)] and #[inline] callees are
//     still seen, with the right site; also with opt-level=3 plus debug info (the frame of p itself loses its
//     position there, which is not read). The fixtures are built in debug: the configuration that was
//     checked most, with no optimization to reorder things. Tail calls (`fn f() { probe() }`) keep their frame
//     in debug and in release.
//   - Closures and calls from inside std. A closure run by std (Iterator::map, Option::map, Result::map_err,
//     sort_by) shows many std frames between the closure and the fixture. The first fixture frame above is
//     the site, and via: "std" is set. The site is the call that drives the iteration, not the adapter: for
//     `v.iter().map(f).collect()` it is the `collect`, not the `map`. Lazy adapters make that the honest
//     answer; via_entry is taken from the source by the harness, never from these frames.
//   - drop_in_place / drop_glue. On this toolchain it is core::ptr::drop_glue::<T> (core::ptr::drop_in_place
//     is skipped as well, in case another toolchain prints it). The frame above it is the fixture function
//     with the position of the closing brace of the scope (the `}` of the block or function), also while a
//     panic unwinds. Drop::drop is therefore attributed to the line that ends the scope, with no via. A
//     temporary dropped at the end of a statement is attributed to the `;` that ends it (also when the
//     statement goes over several lines). The temporary of a block's tail expression (no `;`) is attributed
//     to the last character of that expression; the temporaries of an `if let` condition, in the then and the
//     else path alike, to the `}` that ends the then block. An explicit drop(x) shows std's
//     core::mem::drop::<T> frame between the glue and the fixture, so the call is via: "std" and the site is
//     the start of drop(x). (The meaning of each case for the truth is in harness/truth/rust.go.)
//   - core::ops::function and std::rt. <f as core::ops::function::Fn*>::call* frames are the forwarding of
//     calls through fn items, &F, &dyn Fn and Box<dyn Fn*> (also ::{shim:vtable#N}). They are skipped without
//     via, because the source called the function value itself (`f()`): an explicit call, not a std call.
//     std::rt::lang_start, __rust_begin_short_backtrace and std::panicking::catch_unwind frames are only above
//     the driver or below main; the walk stops at the runtime frame or the fixture frame before it reaches
//     them.
//   - Cost: the first capture takes about 6 ms (loading the debug info), then about 60-80 us each.
//
// What can still be wrong (the fragility). The frame names of std (drop_glue, the core::ops::function shims,
// the Box<dyn Fn> impl) are not an API. A std change can add a glue frame that is_glue does not know; the
// effect is a via: "std" that the row's implicit_calls check reports (both ways), not a silent wrong site.
// A Drop of a value inside a function that is itself being dropped, or a Drop that runs during a panic of
// another fixture function, are attributed to the frame that holds them (the closing brace); not checked
// against every template. The end of a call: the wrapper of the temporary copy is
// `let _a = rt::p("<id>").guard();`; the guard says panic when the thread is unwinding and was not at the
// entry, else return. A function that is left by std::process::exit or an abort does not end (and the run is
// over anyway). An async body's end is not the function's: see the async notes in harness/truth/rust.go.
// the template puts the probe in the body.
//
// # Threads
//
// State is per thread (thread_local!: the mark log, the activations, the open-call map, the decision
// sequence, the panic message). t(), d() and p() go through with_state, which panics with "called outside a
// run" on a thread where the driver did not start a run, so nothing is recorded quietly (an Act dropped on a
// thread with no run does not panic: its end goes to the LATE list, and the run that finds it fails). Even
// with the state handed over, a child's backtrace starts at std's thread entry and has no fixture frame above
// the closure, so its first call would look as if the driver called it (empty file, line 0), with no edge
// from the spawn site; the wrappers below supply the site.
//
// Rows that need a second thread. No grammar row does. AsyncBlockExpression, AwaitExpression and async fn
// need an executor, not a thread (a hand-written block_on that polls on the current thread). Closures (also
// move), StaticItem, ItemSafety (unsafe impl Send/Sync), traits with Send/Sync bounds, thread_local!, Mutex,
// Arc and a channel with both ends on one thread only use or declare thread-related things. Only some std
// traps need one: thread::spawn + JoinHandle::join (also a child that panics: join gives Err) and
// thread::scope (the end of the scope joins) are `template` (hand-over); two producers on one mpsc channel,
// a Mutex/Condvar/Barrier between two live threads, thread::Builder with live threads have no forced order
// and are `nondeterministic`.
//
// The rule:
//
//  1. Same thread (the default). Every grammar row, and every trap that needs no second thread, runs on one
//     thread: a move closure is called directly, async uses block_on. No change in this file.
//  2. Hand-over, for spawn then join in order. This file provides a spawn and a scope wrapper. The committed
//     fixture calls std::thread::spawn(..) and std::thread::scope(..) as a program would; take-truth replaces
//     `std::thread` with `crate::rt` in those two calls of the copy it runs (harness/wrap: the copy keeps the
//     line count, and a position the run reports is mapped back, so the spawn column is the committed one).
//     Any other use of thread:: (a `use`, thread::Builder) cannot be wrapped by text and fails the take; no
//     row has one. A check in `go test ./harness/gen` fails when a committed fixture holds rt::spawn or
//     rt::scope. The wrapper gives the child a copy of the log, and join (or the end of scope) appends the
//     child's marks, calls and activations to the parent's, in order, so the truth has the full `scope: run`
//     order. The child's first call has the spawn site as its site (the wrapper records it, since the
//     backtrace cannot), and the std entry the fixture would call is written as via_entry
//     (std::thread::spawn, std::thread::scope). Determinism: join fixes the order only between the joiner
//     and the child (all the child's marks come after the spawn and before join returns), so the template
//     spawns and joins before it goes on and has one live thread at a time. A child answers d() from the
//     spawner's sequence, from the cursor at the spawn, and sink() into its own record; join appends the
//     child's sinks and takes over its cursor (G18: the body of a context runs in the child). With one live
//     child that order is the code's; a second live child marks the run nondeterministic.
//  3. nondeterministic, for two live threads. The row has a fixture and the deterministic truth, as Go's `go`
//     statement: the `scope: func` sequences of each function and the calls; the run line is
//     {"scope":"run","omitted":"nondeterministic",...}. Each function stays on one thread, d() is called in
//     the spawner only, and the spawner waits until a child has started before the next spawn. Each child
//     keeps a log of its own, as in 2, appended at join in the order of the joins, which is the order of the
//     code and not of the run; the function lines and the calls do not depend on it, and the repeat runs
//     (rt.Repeats) compare the runs without the order.
//
// The wrapper. rt::spawn(f) returns a rt::JoinHandle whose join appends the child's log and returns std's
// Result; rt::scope(|s| ..) takes `s` by value (s.spawn(..), ScopedJoinHandle::join), joins the children left
// over at its end in spawn order and panics if one of them did, as std does. The child keeps its own log even
// if it panics, so join gives Err and the marks up to the panic are in the run. The runtime writes the
// child's first call as via: "std" with the spawn site and a via_entry (std::thread::spawn or
// std::thread::scope); a second spawn before the first join sets "nondeterministic":true on the run (the take
// decides from the row's state), a child not joined at the end of the run fails the run.
// Not joined is checked also when the run ends in a panic: the marks of a child that was never joined are not
// in the log, so the run is an error and not a quiet loss (rt::scope joins its children even when its body
// panics, merges their logs, then rethrows). `nested` is per thread (an ActRec of a child is nested: false
// when the spawner still has the same function open: the activations are of different threads, and the
// check is of recursion on one stack). The spawn column is Location::caller() of rt::spawn(..) /
// s.spawn(..), which is the span rustc also gives the backtrace for a call site: the start of the method
// name for s.spawn(..), the start of the path for a path call such as rt::spawn(..); the fixtures call
// std::thread::spawn(..) and the copy crate::rt::spawn(..), which start at the same column, so the site is
// the start of the path in the committed text. The take reads the run's nondeterministic and the calls'
// via_entry and fails if the run's flag and the row's state disagree, or the runtime's via_entry and the one
// read from the source do.

use std::any::Any;
use std::backtrace::Backtrace;
use std::cell::RefCell;
use std::collections::BTreeMap;
use std::panic::{self, AssertUnwindSafe};
use std::sync::atomic::{AtomicI64, Ordering};
use std::sync::Mutex;

/// The number of d() calls above which a run is aborted with an error.
pub const MAX_D: usize = 8;

/// The loop bound of the templates (`while n < K_LOOP && d()`), a constant of the table.
pub const K_LOOP: usize = 2;

/// End values of a run.
pub const END_RETURN: &str = "return";
pub const END_PANIC: &str = "panic";

#[derive(Default)]
struct State {
    active: bool,
    seq: Vec<bool>,
    cur: usize,
    count: usize,
    marks: Vec<i32>,
    lines: Vec<u32>,
    // What sink() received in this run (§4).
    sinks: Vec<i64>,
    // What sink_string() received in this run, apart from sinks.
    string_sinks: Vec<String>,
    fixture: String,
    calls: Vec<Call>,
    acts: Vec<ActRec>,
    open: BTreeMap<String, usize>,
    // The first error the probes found: the run goes on and fails at its end, so that an
    // attribution error is not mistaken for a panic of the fixture.
    error: Option<String>,
    // Set on the state of a thread started by `spawn` / `Scope::spawn`.
    child: Option<Spawn>,
    // Set while the closure of `scope` runs on the spawner: where `scope` was called. The closure is called by std, through the
    // wrapper, so its first frame has no fixture frame above it and would look as if the driver called it.
    scope_site: Option<Spawn>,
    // Children spawned and not yet joined (merged).
    live: usize,
    // Two children were alive at once: the order of the marks is the scheduler's.
    nondet: bool,
}

/// Where a child was spawned, and the std entry the wrapper stands for.
#[derive(Clone, Copy)]
struct Spawn {
    /// The file of the site as rustc names it (`Location::file`); `fixture_file` maps it to the fixture's own path.
    file: &'static str,
    line: u32,
    col: u32,
    entry: &'static str,
}

thread_local! {
    static STATE: RefCell<State> = RefCell::new(State::default());
    // The message of the last panic of this thread, written by the driver's hook.
    static PANIC: RefCell<Option<String>> = const { RefCell::new(None) };
    // Records that arrived after their run ended.
    static LATE: RefCell<Vec<String>> = const { RefCell::new(Vec::new()) };
}

/// The panic value d() aborts a run with when it was called more than MAX_D times.
struct TooManyD;

fn with_state<T>(what: &str, f: impl FnOnce(&mut State) -> T) -> T {
    let r = STATE.with(|s| {
        let mut s = s.borrow_mut();
        if s.active { Some(f(&mut s)) } else { None }
    });
    match r {
        Some(v) => v,
        None => panic!("rt: {what} called outside a run (on a thread the driver did not start?)"),
    }
}

/// Appends a mark to the current run, with the line of the call (the generated fixture's
/// own line; the harness maps it to the enclosing function, §2.4).
#[track_caller]
pub fn t(n: i32) {
    let line = panic::Location::caller().line();
    with_state(&format!("t({n})"), |s| {
        s.marks.push(n);
        s.lines.push(line);
    });
}

/// The next decision: seq[cur] if cur < seq.len(), else false. Over MAX_D calls it
/// aborts the run, so an unbounded loop on d() fails instead of hanging.
pub fn d() -> bool {
    let (r, over) = with_state("d()", |s| {
        let r = s.seq.get(s.cur).copied().unwrap_or(false);
        s.cur += 1;
        s.count += 1;
        (r, s.count > MAX_D)
    });
    if over {
        panic::panic_any(TooManyD);
    }
    r
}

/// One execution.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Run {
    pub marks: Vec<i32>,
    /// `lines[i]` is the line of the t() call that made `marks[i]`.
    pub lines: Vec<u32>,
    /// What `sink()` received, in order (the value-flow check, §4).
    pub sinks: Vec<i64>,
    /// What `sink_string()` received, in order (not read by the drivers yet).
    pub string_sinks: Vec<String>,
    /// The decision sequence the run really answered.
    pub answered: Vec<bool>,
    pub end: &'static str,
    /// The message of the panic that ended the run, if it had one.
    pub panic: Option<String>,
    /// Deduplicated, in the order first observed.
    pub calls: Vec<Call>,
    /// Every activation of a probed function, in the order of entry.
    pub acts: Vec<ActRec>,
    /// Two spawned threads were alive at once: the whole-run order is not deterministic.
    pub nondeterministic: bool,
}

/// One observed call: the callee id and where it was called from. `file` is empty (and
/// line/col 0) when no fixture frame is above the callee: the driver called it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Call {
    pub callee: String,
    pub file: String,
    pub line: u32,
    pub col: u32,
    /// The caller is std (a closure run by `sort_by`, `map`, ...); the site is the nearest fixture frame above.
    pub via_std: bool,
    /// The std entry the wrapper stands for (`std::thread::spawn`); empty for every other call.
    pub via_entry: String,
}

/// One activation (one call) of a function of the fixture (§2.4): p() at the start of its
/// body opens it and the function's own exit closes it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct ActRec {
    pub callee: String,
    /// `marks.len()` when it started.
    pub entry: usize,
    /// "return" or "panic"; empty while open.
    pub end: String,
    /// Another activation of the same function was still open when it started.
    pub nested: bool,
}

fn json_str(s: &str) -> String {
    let mut o = String::from("\"");
    for c in s.chars() {
        match c {
            '"' => o.push_str("\\\""),
            '\\' => o.push_str("\\\\"),
            c if (c as u32) < 0x20 => o.push_str(&format!("\\u{:04x}", c as u32)),
            c => o.push(c),
        }
    }
    o.push('"');
    o
}

impl Call {
    pub fn json(&self) -> String {
        let via = if self.via_std { ",\"via\":\"std\"" } else { "" };
        let entry = if self.via_entry.is_empty() { String::new() } else { format!(",\"via_entry\":{}", json_str(&self.via_entry)) };
        format!(
            "{{\"callee\":{},\"file\":{},\"line\":{},\"col\":{}{via}{entry}}}",
            json_str(&self.callee), json_str(&self.file), self.line, self.col
        )
    }
}

impl Run {
    pub fn json(&self) -> String {
        let nums = |v: &[String]| format!("[{}]", v.join(","));
        let answered: Vec<String> = self.answered.iter().map(|b| b.to_string()).collect();
        let lines: Vec<String> = self.lines.iter().map(|n| n.to_string()).collect();
        let marks: Vec<String> = self.marks.iter().map(|n| n.to_string()).collect();
        let acts: Vec<String> = self
            .acts
            .iter()
            .map(|a| {
                let nested = if a.nested { ",\"nested\":true" } else { "" };
                format!("{{\"callee\":{},\"entry\":{},\"end\":{}{nested}}}", json_str(&a.callee), a.entry, json_str(&a.end))
            })
            .collect();
        let calls: Vec<String> = self.calls.iter().map(Call::json).collect();
        let nondet = if self.nondeterministic { ",\"nondeterministic\":true" } else { "" };
        // like the Go and Dart run JSON: only if something was recorded
        let string_sinks = if self.string_sinks.is_empty() {
            String::new()
        } else {
            let v: Vec<String> = self.string_sinks.iter().map(|s| json_str(s)).collect();
            format!(",\"string_sinks\":{}", nums(&v))
        };
        format!(
            "{{\"acts\":{},\"answered\":{},\"calls\":{},\"end\":\"{}\",\"lines\":{},\"marks\":{}{string_sinks}{nondet}}}",
            nums(&acts), nums(&answered), nums(&calls), self.end, nums(&lines), nums(&marks)
        )
    }
}

fn message(p: &(dyn Any + Send)) -> Option<String> {
    p.downcast_ref::<&str>().map(|s| s.to_string()).or_else(|| p.downcast_ref::<String>().cloned())
}

// The panic hook is process-wide: one driver at a time installs it (tests run in threads).
static HOOK: Mutex<()> = Mutex::new(());

/// Runs `body` with the driver's panic hook: silent, and it records the message of a panic
/// in the panicking thread. The previous hook is put back afterwards.
fn with_hook<T>(body: impl FnOnce() -> T) -> T {
    let _g = HOOK.lock().unwrap_or_else(|e| e.into_inner());
    let prev = panic::take_hook();
    panic::set_hook(Box::new(|info| {
        let m = message(info.payload());
        PANIC.with(|p| *p.borrow_mut() = m);
    }));
    let out = panic::catch_unwind(AssertUnwindSafe(body));
    panic::set_hook(prev);
    match out {
        Ok(v) => v,
        Err(e) => panic::resume_unwind(e),
    }
}

fn check_late() -> Result<(), String> {
    let late = LATE.with(|l| std::mem::take(&mut *l.borrow_mut()));
    if late.is_empty() {
        return Ok(());
    }
    Err(format!("rt: records arrived after their run ended (a guard outlived the fixture): {}", late.join("; ")))
}

fn run_once(prefix: &[bool], fixture: &str, f: &dyn Fn()) -> Result<Run, String> {
    check_late()?;
    STATE.with(|s| {
        *s.borrow_mut() = State { active: true, seq: prefix.to_vec(), fixture: fixture.to_string(), ..State::default() }
    });
    PANIC.with(|p| *p.borrow_mut() = None);
    let res = panic::catch_unwind(AssertUnwindSafe(f));
    let s = STATE.with(|s| std::mem::take(&mut *s.borrow_mut())); // also ends the run
    let msg = PANIC.with(|p| p.borrow_mut().take());
    let (end, panic) = match res {
        Ok(()) => (END_RETURN, None),
        Err(e) if e.is::<TooManyD>() => (END_RETURN, None), // reported below
        Err(_) => (END_PANIC, Some(msg.unwrap_or_default())),
    };
    if s.count > MAX_D {
        return Err(format!("rt: {} d() calls in one run (limit {MAX_D})", s.count));
    }
    if let Some(e) = s.error {
        return Err(e);
    }
    if let Some(a) = s.acts.iter().find(|a| a.end.is_empty()) {
        return Err(format!("rt: the activation of {} did not end before the run did", a.callee));
    }
    // also when the run ended in a panic: the marks of a child that was never joined are not in the log (§2.7)
    if s.live > 0 {
        return Err(format!("rt: {} spawned thread(s) were not joined before the run ended", s.live));
    }
    check_late()?;
    let mut answered = vec![false; s.count];
    answered[..prefix.len().min(s.count)].copy_from_slice(&prefix[..prefix.len().min(s.count)]);
    Ok(Run { marks: s.marks, lines: s.lines, sinks: s.sinks, string_sinks: s.string_sinks, answered, end, panic, calls: s.calls, acts: s.acts, nondeterministic: s.nondet })
}

/// Runs `f` once with `prefix` as the decision sequence (the fresh_process path).
pub fn run_seq(prefix: &[bool], fixture: &str, f: &dyn Fn()) -> Result<Run, String> {
    with_hook(|| run_once(prefix, fixture, f))
}

/// Parses "--seq" values such as "1,0,1"; the empty string is the empty sequence.
pub fn parse_seq(s: &str) -> Result<Vec<bool>, String> {
    if s.is_empty() {
        return Ok(vec![]);
    }
    s.split(',')
        .map(|x| match x.trim() {
            "1" => Ok(true),
            "0" => Ok(false),
            _ => Err(format!("rt: bad decision {x:?} in sequence {s:?}")),
        })
        .collect()
}

/// Renders a sequence as "1,0,1" (the --seq form).
pub fn format_seq(s: &[bool]) -> String {
    s.iter().map(|&b| if b { "1" } else { "0" }).collect::<Vec<_>>().join(",")
}

/// Walks the decision tree depth first (§2.1) and returns every run. The all-false run
/// comes first and is run again last; the results must be equal.
pub fn explore(fixture: &str, f: &dyn Fn()) -> Result<Vec<Run>, String> {
    with_hook(|| {
        fn walk(prefix: &[bool], fx: &str, f: &dyn Fn(), runs: &mut Vec<Run>) -> Result<(), String> {
            let r = run_once(prefix, fx, f)?;
            let answered = r.answered.clone();
            runs.push(r);
            for i in prefix.len()..answered.len() {
                let mut child = answered[..i].to_vec();
                child.push(true);
                walk(&child, fx, f, runs)?;
            }
            Ok(())
        }
        let mut runs = vec![];
        walk(&[], fixture, f, &mut runs)?;
        if runs[0] != run_once(&[], fixture, f)? {
            return Err("rt: isolation check failed: the all-false run differs between first and last \
                (state leaks between runs, in marks or calls; mark the fixture fresh_process)"
                .to_string());
        }
        check_late()?;
        Ok(runs)
    })
}

/// The driver: explores, or runs one sequence given as `--seq 1,0,1`. `fixture` is the file
/// name of the fixture (`fixture.rs`): frames in it are the fixture's. It returns the JSON
/// document (no trailing newline); an error is for stderr, exit status 1.
pub fn driver(args: &[String], fixture: &str, entry: &dyn Fn()) -> Result<String, String> {
    let (mode, runs) = match args.iter().position(|a| a == "--seq") {
        Some(i) => ("seq", vec![run_seq(&parse_seq(args.get(i + 1).map_or("", |s| s))?, fixture, entry)?]),
        None => ("explore", explore(fixture, entry)?),
    };
    let runs: Vec<String> = runs.iter().map(Run::json).collect();
    Ok(format!("{{\"mode\":\"{mode}\",\"runs\":[{}]}}", runs.join(",")))
}

/// A JSON string literal of `s`.
fn json_string(s: &str) -> String {
    let mut o = String::from("\"");
    for c in s.chars() {
        match c {
            '"' => o.push_str("\\\""),
            '\\' => o.push_str("\\\\"),
            c if (c as u32) < 0x20 => o.push_str(&format!("\\u{:04x}", c as u32)),
            c => o.push(c),
        }
    }
    o.push('"');
    o
}

/// Parses the source values of "--flows": "-1,6,-37".
pub fn parse_sources(s: &str) -> Result<Vec<i64>, String> {
    s.split(',').map(|x| x.trim().parse::<i64>().map_err(|_| format!("rt: bad source value {x:?} in {s:?}"))).collect()
}

static SOURCE: AtomicI64 = AtomicI64::new(-1);

/// The source of the value-flow variants (§4): the value of the current pass of the check
/// (-1 outside it). The variants call it as `source()`.
pub fn source() -> i64 {
    SOURCE.load(Ordering::SeqCst)
}

/// The sink of the value-flow variants: records what it receives in the current run.
pub fn sink(v: i64) {
    with_state("sink()", |s| {
        s.sinks.push(v);
    });
}

/// The string form of `source()` (docs/SPEC.md §4): "src" and the decimal of the source value
/// ("src-1" outside a flow check), so that it changes with it.
///
/// A source value of `PROBE_BASE` or more is a probe pass of the stdlib take (docs/SPEC.md §10): it returns the probe string
/// `PROBE_STRINGS[value - PROBE_BASE]`. The list is the same in the Go and Dart runtimes (a test of harness/truth compares them).
pub fn source_string() -> String {
    let v = source();
    match usize::try_from(v - PROBE_BASE) {
        Ok(i) if i < PROBE_STRINGS.len() => PROBE_STRINGS[i].to_string(),
        _ => match usize::try_from(v - HTML_BASE) {
            Ok(i) if i < HTML_STRINGS.len() => HTML_STRINGS[i].to_string(),
            _ => format!("src{}", v),
        },
    }
}

/// The HTML pass of the stdlib take (docs/SPEC.md §10): a source value of `HTML_BASE` or more returns `HTML_STRINGS[value - HTML_BASE]`, a source
/// string with the characters that HTML and XML escape. The list is the same in the Go and Dart runtimes (a test of harness/truth compares them).
pub const HTML_BASE: i64 = 2_000_000;
pub const HTML_STRINGS: [&str; 1] = ["<src7>&\"'"];

pub const PROBE_BASE: i64 = 1_000_000;
pub const PROBE_STRINGS: [&str; 9] = ["12345", "-7", "true", "false", "", "{\"a\":1}", "aGVsbG8=", "68656c6c6f", "a%20b"];

/// The sink of the string variants: records the string in the run, apart from `sink()`, so
/// the int traces do not change. It takes anything that is a string (`String`, `&str`, `&String`), so that a
/// body writes `sink_string(x)` with `x: String` as it writes `sink(x)` for an `i64`.
pub fn sink_string(v: impl AsRef<str>) {
    with_state("sink_string()", |s| {
        s.string_sinks.push(v.as_ref().to_string());
    });
}

/// The value-flow check (§4): every variant is explored once per source value. The result
/// is, per variant (sorted by name) and source value, the sink traces of its runs (one list
/// of the values the sink received per run, in the order of the decision sequences), as the
/// JSON `{"flows":{"flow_x":[[[1,2],[3]],..]}}`. The harness decides whether they differ. The string sinks of the
/// string variants (§4.3) are the same per variant, source value and run, under `"strings"`, for the variants
/// that recorded one: `{"flows":{..},"strings":{"flow_x":[[["src6"],..],..]}}`.
pub fn run_flows(fixture: &str, variants: &[(&str, &dyn Fn())], sources: &[i64]) -> Result<String, String> {
    run_flows_calls(fixture, variants, sources, false)
}

/// `run_flows`; with `calls` the result also has `"calls":{"flow_x":[..]}`: the calls the probes saw in each variant's runs, over all its
/// source values, deduplicated in the order first seen (the combos set).
pub fn run_flows_calls(fixture: &str, variants: &[(&str, &dyn Fn())], sources: &[i64], calls: bool) -> Result<String, String> {
    // SOURCE goes back to -1 on every way out, an error included.
    struct Reset;
    impl Drop for Reset {
        fn drop(&mut self) {
            SOURCE.store(-1, Ordering::SeqCst);
        }
    }
    let _reset = Reset;
    let mut vs: Vec<&(&str, &dyn Fn())> = variants.iter().collect();
    vs.sort_by_key(|v| v.0);
    let (mut out, mut strs, mut logs) = (vec![], vec![], vec![]);
    for (name, f) in vs.iter().map(|v| (v.0, v.1)) {
        let (mut per, mut sper, mut any_str, mut log) = (vec![], vec![], false, Vec::<Call>::new());
        for &v in sources {
            SOURCE.store(v, Ordering::SeqCst);
            let runs = explore(fixture, f).map_err(|e| format!("{name} (source {v}): {e}"))?;
            for c in runs.iter().flat_map(|r| &r.calls) {
                if !log.contains(c) {
                    log.push(c.clone());
                }
            }
            let traces: Vec<String> = runs
                .iter()
                .map(|r| format!("[{}]", r.sinks.iter().map(i64::to_string).collect::<Vec<_>>().join(",")))
                .collect();
            per.push(format!("[{}]", traces.join(",")));
            let straces: Vec<String> = runs
                .iter()
                .map(|r| format!("[{}]", r.string_sinks.iter().map(|x| json_string(x)).collect::<Vec<_>>().join(",")))
                .collect();
            sper.push(format!("[{}]", straces.join(",")));
            any_str |= runs.iter().any(|r| !r.string_sinks.is_empty());
        }
        out.push(format!("\"{name}\":[{}]", per.join(",")));
        logs.push(format!("\"{name}\":[{}]", log.iter().map(Call::json).collect::<Vec<_>>().join(",")));
        if any_str {
            strs.push(format!("\"{name}\":[{}]", sper.join(",")));
        }
    }
    let mut doc = format!("{{\"flows\":{{{}}}", out.join(","));
    if !strs.is_empty() {
        doc += &format!(",\"strings\":{{{}}}", strs.join(","));
    }
    if calls {
        doc += &format!(",\"calls\":{{{}}}", logs.join(","));
    }
    Ok(doc + "}")
}

/// The driver of a fixture with value-flow variants: `--flows <values>` runs them (the
/// check of §4), anything else is `driver`.
pub fn driver_flows(args: &[String], fixture: &str, entry: &dyn Fn(), variants: &[(&str, &dyn Fn())]) -> Result<String, String> {
    driver_flows_in(args, fixture, &[], entry, variants)
}

/// `driver_flows` for a fixture of several files (the combos set): `files` are the other files of the fixture, as paths below its
/// directory. `--flow-calls` also prints the call log of each variant.
pub fn driver_flows_in(args: &[String], fixture: &str, files: &[&str], entry: &dyn Fn(), variants: &[(&str, &dyn Fn())]) -> Result<String, String> {
    *lock(&EXTRA_FILES) = files.iter().map(|f| f.to_string()).collect();
    match args.iter().position(|a| a == "--flows") {
        Some(i) => {
            // "--flows 1,2:ctrl_a,ctrl_b" runs the listed variants only, with all the source values (the probe pass of the control rows)
            let spec = args.get(i + 1).map_or("", |s| s);
            let (srcs, only) = spec.split_once(':').unwrap_or((spec, ""));
            let vs: Vec<(&str, &dyn Fn())> = variants.iter().filter(|v| only.is_empty() || only.split(',').any(|n| n == v.0)).copied().collect();
            run_flows_calls(fixture, &vs, &parse_sources(srcs)?, args.iter().any(|a| a == "--flow-calls"))
        }
        None => driver(args, fixture, entry),
    }
}

// ---------------------------------------------------------------------------------------
// The call probe (§2.3, §2.4). Everything that reads backtrace text is in this section.

/// A frame of `Backtrace`'s `Display` text: `  3: symbol` and, below it, `at path:line:col`.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Frame {
    pub symbol: String,
    /// Empty when the frame has no `at` line.
    pub file: String,
    /// 0 when there is no position.
    pub line: u32,
    /// 0 when there is no column (frames of precompiled std have `file:line` only).
    pub col: u32,
}

impl Frame {
    /// The path of the fixture file the frame is in: `name` (matched by its last path segment, as ever), or one of the extra files of a
    /// combo fixture (`carrier.rs`, `ext/src/lib.rs`), matched as a path below the fixture's directory. None for any other frame.
    fn fixture_file(&self, name: &str) -> Option<String> {
        if self.line == 0 {
            return None;
        }
        if self.file.rsplit('/').next() == Some(name) {
            return Some(name.to_string());
        }
        let file = self.file.strip_prefix("./").unwrap_or(&self.file);
        lock(&EXTRA_FILES).iter().find(|x| file == x.as_str() || file.ends_with(&format!("/{x}"))).cloned()
    }
}

/// The other files of a combo fixture, as paths below the fixture's directory: set by `driver_flows_in`, once
/// per process. The library crate `ext/` calls the same runtime (one crate, so one thread-local state), and its frames are fixture frames.
static EXTRA_FILES: Mutex<Vec<String>> = Mutex::new(Vec::new());

fn parse_pos(s: &str) -> Option<(String, u32, u32)> {
    let (rest, last) = s.rsplit_once(':')?;
    let last: u32 = last.parse().ok()?;
    if let Some((path, line)) = rest.rsplit_once(':') {
        if let Ok(line) = line.parse::<u32>() {
            return Some((path.to_string(), line, last));
        }
    }
    Some((rest.to_string(), last, 0))
}

/// Parses the text of `Backtrace::force_capture()`. The text is not a stable API: the shape
/// is pinned to what the checked toolchain prints (the captured texts in testdata/ are the
/// tests) and any other line is an error, never skipped.
pub fn parse_backtrace(text: &str) -> Result<Vec<Frame>, String> {
    let mut out: Vec<Frame> = vec![];
    for l in text.lines() {
        let t = l.trim_start();
        if let Some(pos) = t.strip_prefix("at ") {
            let last = out.last_mut().filter(|f| f.line == 0 && f.file.is_empty());
            let (file, line, col) = parse_pos(pos).ok_or_else(|| bad(l))?;
            let f = last.ok_or_else(|| bad(l))?;
            (f.file, f.line, f.col) = (file, line, col);
        } else if let Some((n, sym)) = t.split_once(": ") {
            if n.parse::<usize>().ok() != Some(out.len()) || sym.is_empty() {
                return Err(bad(l));
            }
            out.push(Frame { symbol: sym.to_string(), file: String::new(), line: 0, col: 0 });
        } else {
            return Err(bad(l));
        }
    }
    if out.is_empty() {
        return Err("rt: the backtrace has no frames (disabled or unsupported?)".to_string());
    }
    Ok(out)
}

fn bad(l: &str) -> String {
    format!("rt: unknown backtrace line {l:?}: the parser is pinned to the shape of the checked toolchain (see the header of rt.rs)")
}

/// Frames that only forward a call and are no std function the fixture called: the drop glue
/// of a value going out of scope, and the `Fn*::call*` forwarding of function items, closures,
/// `&F` and `Box<dyn Fn*>` (also their `{shim:..}`). They are skipped without `via`.
fn is_glue(sym: &str) -> bool {
    if sym.starts_with("core::ptr::drop_glue") || sym.starts_with("core::ptr::drop_in_place") {
        return true;
    }
    if !sym.starts_with('<') || !sym.contains(" as core::ops::function::Fn") {
        return false;
    }
    let sym = match sym.rfind("::{shim:") {
        Some(i) if sym.ends_with('}') => &sym[..i],
        _ => sym,
    };
    matches!(sym.rsplit("::").next(), Some("call" | "call_mut" | "call_once"))
}

/// The functions that `#[global_allocator]` generates for the static (`__rustc::__rust_alloc`, `__rust_dealloc`, ... on the checked toolchain; the
/// older `__rg_*` names too), with or without a `__rustc::` prefix. The compiler places them at the static, in the fixture file.
fn is_alloc_shim(sym: &str) -> bool {
    sym.rsplit("::").next().is_some_and(|n| matches!(n, "__rust_alloc" | "__rust_dealloc" | "__rust_realloc" | "__rust_alloc_zeroed" | "__rg_alloc" | "__rg_dealloc" | "__rg_realloc" | "__rg_alloc_zeroed"))
}

/// The site of a call, from the frames of the probe `probe` (its own symbol). Frames: the
/// probe, the callee (must be in the fixture file with a position), then the callers. The
/// site is the first fixture frame above the callee, with the glue skipped; any other frame
/// before it is std, which sets `via_std`. A frame of the runtime (`driver`, its module path
/// followed by `::`) before any fixture frame means the driver called the callee: no site.
/// Anything else is an error: this never guesses.
pub fn attribute(frames: &[Frame], probe: &str, driver: &str, fixture: &str, callee: &str) -> Result<Call, String> {
    let at = frames.iter().position(|f| f.symbol == probe).ok_or_else(|| format!("rt: no frame {probe} in the backtrace of p({callee})"))?;
    let me = frames.get(at + 1).filter(|f| f.fixture_file(fixture).is_some());
    if me.is_none() {
        let what = frames.get(at + 1).map_or("nothing".to_string(), |f| format!("{} at {}:{}", f.symbol, f.file, f.line));
        return Err(format!("rt: p({callee}) was not called from a function of {fixture} with a known position, but from {what}"));
    }
    let mut call = Call { callee: callee.to_string(), file: String::new(), line: 0, col: 0, via_std: false, via_entry: String::new() };
    for f in &frames[at + 2..] {
        // The shim that `#[global_allocator]` generates stands at the static, which is no call of the source: it is not the site.
        if is_alloc_shim(&f.symbol) {
            call.via_std = true;
            continue;
        }
        if f.file.rsplit('/').next() == Some(fixture) || f.fixture_file(fixture).is_some() {
            if f.line == 0 {
                return Err(format!("rt: the frame {} of {fixture} above p({callee}) has no line", f.symbol));
            }
            (call.file, call.line, call.col) = (f.fixture_file(fixture).unwrap_or_else(|| fixture.to_string()), f.line, f.col);
            return Ok(call);
        }
        if f.symbol.starts_with(driver) {
            call.via_std = false;
            return Ok(call);
        }
        if !is_glue(&f.symbol) {
            call.via_std = true;
        }
    }
    Err(format!("rt: no fixture frame and no driver frame above p({callee})"))
}

/// The activation p() opened. Close it with [`Act::guard`] (the wrapper that take-truth
/// adds in a temporary copy: `let _a = rt::p("<id>").guard();`) or [`Act::end`]. A fixture
/// that is not wrapped leaves its activations open and the run fails, as in Go.
#[derive(Clone, Copy, Debug)]
#[must_use]
pub struct Act(usize);

/// Closes its activation when it goes out of scope: "panic" if the function is being left by
/// an unwinding panic that began inside it, else "return".
pub struct Guard {
    act: Act,
    was_panicking: bool,
}

impl Act {
    pub fn guard(self) -> Guard {
        Guard { act: self, was_panicking: std::thread::panicking() }
    }

    /// Closes the activation with `end`. The first end wins.
    pub fn end(self, end: &str) {
        let done = STATE.with(|s| {
            let Ok(mut s) = s.try_borrow_mut() else { return false };
            if !s.active {
                return false;
            }
            let (callee, was_open) = match s.acts.get_mut(self.0) {
                Some(a) if a.end.is_empty() => {
                    a.end = end.to_string();
                    (a.callee.clone(), true)
                }
                Some(a) => (a.callee.clone(), false),
                None => return true,
            };
            if was_open {
                if let Some(n) = s.open.get_mut(&callee) {
                    *n -= 1;
                }
            }
            true
        });
        if !done {
            LATE.with(|l| l.borrow_mut().push(format!("activation {} ended outside a run", self.0)));
        }
    }
}

impl Drop for Guard {
    fn drop(&mut self) {
        let unwinding = std::thread::panicking() && !self.was_panicking;
        self.act.end(if unwinding { END_PANIC } else { END_RETURN });
    }
}

/// The call probe: the generated fixture calls it as the first statement of every function
/// it defines, with the callee id "<file>:<line>:<col> Name". It records the call (callee and
/// site from the backtrace) and opens an activation. An attribution failure is not a panic
/// (the fixture could catch it): it is kept and fails the run at its end.
///
/// Debug build, debug info on, no `RUST_BACKTRACE` needed (`force_capture`).
#[inline(never)]
pub fn p(callee: &str) -> Act {
    let text = Backtrace::force_capture().to_string();
    let found = parse_backtrace(&text);
    with_state(&format!("p({callee})"), |s| {
        let call = found.and_then(|fr| attribute(&fr, PROBE, DRIVER, &s.fixture, callee));
        match call {
            Ok(mut c) => {
                // The backtrace of a child ends in the wrapper: its first frame is attributed to the spawn site (the scope's, while a closure of a
                // `scope` runs on a child: a scope started on a child thread is nested in the child's spawn).
                if let (true, Some(sp)) = (c.file.is_empty(), s.scope_site.or(s.child)) {
                    let file = spawn_file(sp.file, &s.fixture);
                    (c.file, c.line, c.col, c.via_std, c.via_entry) = (file, sp.line, sp.col, true, sp.entry.to_string());
                }
                if !s.calls.contains(&c) {
                    s.calls.push(c);
                }
            }
            Err(e) => {
                s.error.get_or_insert(e);
            }
        }
        let n = s.open.entry(callee.to_string()).or_insert(0);
        let nested = *n > 0;
        *n += 1;
        s.acts.push(ActRec { callee: callee.to_string(), entry: s.marks.len(), end: String::new(), nested });
        Act(s.acts.len() - 1)
    })
}

// The symbol of p, and the prefix of the runtime's own frames, as the backtrace prints them
// (the crate name is the one the fixture is built with: `module_path!()` is this module's).
const PROBE: &str = concat!(module_path!(), "::p");
const DRIVER: &str = concat!(module_path!(), "::");

// ---------------------------------------------------------------------------------------
// The gate of a `#[global_allocator]` (`alloc` and `dealloc`). The runtime allocates all the time, for its own
// bookkeeping, std's and the probes', so the fixture's allocator is called only while the fixture has armed the gate (`arm(true)`
// .. `arm(false)`), and never from inside itself: whatever its probe allocates goes to `System`.

thread_local! {
    // Per thread: an allocation of another thread while this one is armed is not the fixture's and is not counted.
    static ARMED: std::cell::Cell<bool> = const { std::cell::Cell::new(false) };
    // Const-initialized and with no destructor: reading it never allocates.
    static BUSY: std::cell::Cell<bool> = const { std::cell::Cell::new(false) };
}

/// Opens or closes the region where the fixture's allocator is called, for the calling thread only: a thread the fixture spawns is
/// not armed, so its allocations are not counted.
pub fn arm(on: bool) {
    ARMED.with(|a| a.set(on));
}

/// The `#[global_allocator]` static of a fixture: `Gate(Counting)` forwards to `Counting` only while armed and not already inside it.
pub struct Gate<A>(pub A);

impl<A> Gate<A> {
    fn enter() -> bool {
        ARMED.try_with(|a| a.get()).unwrap_or(false) && BUSY.try_with(|b| !b.replace(true)).unwrap_or(false)
    }
    fn leave() {
        let _ = BUSY.try_with(|b| b.set(false));
    }
}

unsafe impl<A: std::alloc::GlobalAlloc> std::alloc::GlobalAlloc for Gate<A> {
    unsafe fn alloc(&self, l: std::alloc::Layout) -> *mut u8 {
        unsafe {
            if !Self::enter() {
                return std::alloc::System.alloc(l);
            }
            let r = self.0.alloc(l);
            Self::leave();
            r
        }
    }
    unsafe fn dealloc(&self, p: *mut u8, l: std::alloc::Layout) {
        unsafe {
            if !Self::enter() {
                return std::alloc::System.dealloc(p, l);
            }
            self.0.dealloc(p, l);
            Self::leave();
        }
    }
}

// ---------------------------------------------------------------------------------------
// Threads. The wrappers `spawn` and `scope` give the child a state of
// its own (same fixture, empty logs); `join`, or the end of `scope`, appends the child's marks,
// calls and activations to the joiner's. One live child at a time is deterministic; a second
// spawn before the first join marks the run `nondeterministic`.

/// What a child leaves behind: the part of its state the joiner takes over.
struct Log {
    from: usize,
    cur: usize,
    count: usize,
    sinks: Vec<i64>,
    string_sinks: Vec<String>,
    marks: Vec<i32>,
    lines: Vec<u32>,
    calls: Vec<Call>,
    acts: Vec<ActRec>,
    error: Option<String>,
    nondet: bool,
}

/// Counts a new live child on the spawner and returns what the child needs.
#[track_caller]
fn start(entry: &'static str) -> (String, Spawn, Decisions) {
    let loc = panic::Location::caller();
    with_state("spawn", |s| {
        s.nondet |= s.live > 0;
        s.live += 1;
        (s.fixture.clone(), Spawn { file: loc.file(), line: loc.line(), col: loc.column(), entry }, (s.seq.clone(), s.cur, s.count))
    })
}

/// The decision sequence and the cursor the spawner hands to a child: the spawner waits for the child, so the child answers from the
/// next decision and the joiner goes on after the last one it took (a child that takes none leaves the cursor as it was).
type Decisions = (Vec<bool>, usize, usize);

/// The fixture-relative path of a spawn site's file (`Location::file`): the fixture itself, or one of the extra files of a combo
/// fixture (`carrier.rs`, `ext/src/lib.rs`), as for a frame. Any other path is kept as rustc gave it, so the take refuses it.
fn spawn_file(file: &str, fixture: &str) -> String {
    let f = Frame { symbol: String::new(), file: file.to_string(), line: 1, col: 0 };
    f.fixture_file(fixture).unwrap_or_else(|| file.to_string())
}

/// The body of a child thread: runs `f` with a state of its own and keeps its log even if `f` panics.
fn run_child<T>(fixture: String, sp: Spawn, dec: Decisions, f: impl FnOnce() -> T) -> (std::thread::Result<T>, Log) {
    let from = dec.1;
    STATE.with(|s| *s.borrow_mut() = State { active: true, fixture, child: Some(sp), seq: dec.0, cur: dec.1, count: dec.2, ..State::default() });
    PANIC.with(|p| *p.borrow_mut() = None);
    let res = panic::catch_unwind(AssertUnwindSafe(f));
    let mut s = STATE.with(|s| std::mem::take(&mut *s.borrow_mut()));
    if s.live > 0 {
        s.error.get_or_insert(format!("rt: {} thread(s) spawned by a child were not joined", s.live));
    }
    (res, Log { from, cur: s.cur, count: s.count, sinks: s.sinks, string_sinks: s.string_sinks, marks: s.marks, lines: s.lines, calls: s.calls, acts: s.acts, error: s.error, nondet: s.nondet })
}

/// Appends a child's log to the current thread's, as if the child's code ran at this point.
fn merge(l: Log) {
    with_state("join", |s| {
        let base = s.marks.len();
        // The child answered from the cursor it was given at the spawn. That is the code's order only when nobody else took a decision
        // meanwhile (the spawner after the spawn, or another child) and no other child was live; otherwise two decision points would
        // read the same answer, so the run fails. The same for the sinks: a second live thread makes their order the scheduler's.
        if (l.cur > l.from && s.cur != l.from) || ((l.cur > l.from || !l.sinks.is_empty() || !l.string_sinks.is_empty()) && s.nondet) {
            s.error.get_or_insert("rt: a spawned thread took decisions or sinks while another thread was live or the spawner had decided since the spawn".to_string());
        }
        s.cur = s.cur.max(l.cur);
        s.count = s.count.max(l.count);
        s.sinks.extend(l.sinks);
        s.string_sinks.extend(l.string_sinks);
        s.marks.extend(l.marks);
        s.lines.extend(l.lines);
        for c in l.calls {
            if !s.calls.contains(&c) {
                s.calls.push(c);
            }
        }
        s.acts.extend(l.acts.into_iter().map(|a| ActRec { entry: a.entry + base, ..a }));
        if let Some(e) = l.error {
            s.error.get_or_insert(e);
        }
        s.nondet |= l.nondet;
        s.live -= 1;
    })
}

fn lock<T>(m: &Mutex<T>) -> std::sync::MutexGuard<'_, T> {
    m.lock().unwrap_or_else(|e| e.into_inner())
}

/// The wrapper of `std::thread::JoinHandle`.
pub struct JoinHandle<T>(std::thread::JoinHandle<(std::thread::Result<T>, Log)>);

/// `std::thread::spawn`, with the run handed to the child.
#[track_caller]
pub fn spawn<T: Send + 'static>(f: impl FnOnce() -> T + Send + 'static) -> JoinHandle<T> {
    let (fixture, sp, dec) = start("std::thread::spawn");
    JoinHandle(std::thread::spawn(move || run_child(fixture, sp, dec, f)))
}

impl<T> JoinHandle<T> {
    /// Waits for the child, appends its log, and returns its result: `Err` if it panicked
    /// (its marks up to the panic are in the log).
    pub fn join(self) -> std::thread::Result<T> {
        let (res, log) = self.0.join()?;
        merge(log);
        res
    }
}

type Slot = std::sync::Arc<Mutex<Option<(Log, bool)>>>;

/// The wrapper of `std::thread::Scope`; a fixture takes it by value (`rt::scope(|s| s.spawn(..))`).
#[derive(Clone)]
pub struct Scope<'scope, 'env: 'scope> {
    inner: &'scope std::thread::Scope<'scope, 'env>,
    slots: std::sync::Arc<Mutex<Vec<Slot>>>,
}

pub struct ScopedJoinHandle<'scope, T> {
    inner: std::thread::ScopedJoinHandle<'scope, ()>,
    slot: Slot,
    res: std::sync::Arc<Mutex<Option<std::thread::Result<T>>>>,
}

impl<'scope, 'env> Scope<'scope, 'env> {
    #[track_caller]
    pub fn spawn<T: Send + 'scope>(&self, f: impl FnOnce() -> T + Send + 'scope) -> ScopedJoinHandle<'scope, T> {
        let (fixture, sp, dec) = start("std::thread::scope");
        let slot: Slot = Default::default();
        let res = std::sync::Arc::new(Mutex::new(None));
        lock(&self.slots).push(slot.clone());
        let (slot2, res2) = (slot.clone(), res.clone());
        let inner = self.inner.spawn(move || {
            let (r, log) = run_child(fixture, sp, dec, f);
            let panicked = r.is_err();
            *lock(&res2) = Some(r);
            *lock(&slot2) = Some((log, panicked));
        });
        ScopedJoinHandle { inner, slot, res }
    }
}

impl<T> ScopedJoinHandle<'_, T> {
    pub fn join(self) -> std::thread::Result<T> {
        self.inner.join()?;
        if let Some((log, _)) = lock(&self.slot).take() {
            merge(log);
        }
        lock(&self.res).take().expect("rt: a joined scoped thread left no result")
    }
}

/// `std::thread::scope`: the children not joined by hand are joined at its end, in the order
/// they were spawned; a panic of one of them panics here, as in std.
#[track_caller]
pub fn scope<'env, F, T>(f: F) -> T
where
    F: for<'scope> FnOnce(Scope<'scope, 'env>) -> T,
{
    let loc = panic::Location::caller();
    let slots: std::sync::Arc<Mutex<Vec<Slot>>> = Default::default();
    // A panic of the body: std joins the children and rethrows it. The children's logs are merged before it goes on.
    let out = panic::catch_unwind(AssertUnwindSafe(|| {
        std::thread::scope(|inner| {
            let site = Spawn { file: loc.file(), line: loc.line(), col: loc.column(), entry: "std::thread::scope" };
            let outer = with_state("scope", |s| s.scope_site.replace(site));
            let body = panic::catch_unwind(AssertUnwindSafe(|| f(Scope { inner, slots: slots.clone() })));
            with_state("scope", |s| s.scope_site = outer);
            match body {
                Ok(v) => v,
                Err(e) => panic::resume_unwind(e),
            }
        })
    }));
    let mut panicked = false;
    for slot in lock(&slots).drain(..) {
        if let Some((log, p)) = lock(&slot).take() {
            merge(log);
            panicked |= p;
        }
    }
    let out = match out {
        Ok(v) => v,
        Err(e) => panic::resume_unwind(e),
    };
    if panicked {
        panic!("a scoped thread panicked");
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    fn fixture() {
        t(1);
        if d() {
            t(2);
        } else {
            t(3);
        }
        if d() {
            panic!("boom");
        }
        t(4);
    }

    #[test]
    fn flows_run_once_per_source_value() {
        fn through() {
            let x = source();
            if d() {
                sink(x & 20);
            } else {
                sink(10);
            }
        }
        fn constant() {
            let _ = source();
            sink(7);
        }
        let out = run_flows("rt.rs", &[("flow_b", &constant), ("flow_a", &through)], &[-1, 6]).unwrap();
        assert_eq!(out, r#"{"flows":{"flow_a":[[[10],[20]],[[10],[4]]],"flow_b":[[[7]],[[7]]]}}"#);
        assert_eq!(source(), -1);
        assert!(parse_sources("1,x").is_err());
        // an error in a variant (an unjoined thread is one) still resets SOURCE
        fn bad() {
            let _ = source();
            drop(spawn(|| ()));
        }
        assert!(run_flows("rt.rs", &[("flow_bad", &bad)], &[6]).is_err());
        assert_eq!(source(), -1);
        // the string forms (they share SOURCE, so they are checked here and not in a test of their own)
        assert_eq!(source_string(), "src-1");
        fn v() {
            sink_string(&source_string());
            sink(source_string().len() as i64);
        }
        SOURCE.store(6, Ordering::SeqCst);
        let r = explore("rt.rs", &v);
        SOURCE.store(-1, Ordering::SeqCst);
        let r = r.unwrap();
        assert_eq!(r[0].string_sinks, vec!["src6".to_string()]);
        assert_eq!(r[0].sinks, vec![4]);
        assert!(r[0].json().contains(",\"string_sinks\":[\"src6\"]"), "{}", r[0].json());
        fn bad_str() {
            drop(spawn(|| sink_string("x")));
        }
        assert!(explore("rt.rs", &bad_str).is_err());
        // the run check reports the string sinks apart from the int ones, only for the variants that recorded one;
        // sink_string takes a String as well as a &str
        fn through_str() {
            let x: String = source_string();
            sink_string(x);
        }
        fn constant_str() {
            sink_string("a\"b\\");
        }
        fn int_only() {
            sink(1);
        }
        let vs: [(&str, &dyn Fn()); 3] = [("flow_s", &through_str), ("ctrl_c", &constant_str), ("flow_i", &int_only)];
        let out = run_flows("rt.rs", &vs, &[-1, 6]).unwrap();
        assert_eq!(
            out,
            r#"{"flows":{"ctrl_c":[[[]],[[]]],"flow_i":[[[1]],[[1]]],"flow_s":[[[]],[[]]]},"strings":{"ctrl_c":[[["a\"b\\"]],[["a\"b\\"]]],"flow_s":[[["src-1"]],[["src6"]]]}}"#
        );
        assert!(!run_flows("rt.rs", &[("flow_i", &int_only)], &[6]).unwrap().contains("strings"));
    }

    fn summary(runs: &[Run]) -> Vec<(String, &'static str, Vec<i32>)> {
        runs.iter().map(|r| (format_seq(&r.answered), r.end, r.marks.clone())).collect()
    }

    #[test]
    fn explores_depth_first() {
        let runs = explore("rt.rs", &fixture).unwrap();
        let want = vec![
            ("0,0".to_string(), "return", vec![1, 3, 4]),
            ("1,0".to_string(), "return", vec![1, 2, 4]),
            ("1,1".to_string(), "panic", vec![1, 2]),
            ("0,1".to_string(), "panic", vec![1, 3]),
        ];
        assert_eq!(summary(&runs), want);
        assert_eq!(runs[2].panic.as_deref(), Some("boom"));
        assert_eq!(runs[0].panic, None);
        // lines are the lines of the t() calls: parallel to marks, increasing here
        assert_eq!(runs[0].lines.len(), 3);
        assert!(runs[0].lines[0] < runs[0].lines[1] && runs[0].lines[1] < runs[0].lines[2]);
        assert_eq!(runs[0].lines[0], runs[1].lines[0]);
    }

    #[test]
    fn seq_runs_one_sequence() {
        let r = run_seq(&parse_seq("1,1").unwrap(), "rt.rs", &fixture).unwrap();
        assert_eq!((r.end, r.marks, r.answered), (END_PANIC, vec![1, 2], vec![true, true]));
        // a prefix longer than what the run asks is cut to what it answered
        let r = run_seq(&[true, true, true, true], "rt.rs", &|| t(7)).unwrap();
        assert_eq!((r.marks, r.answered), (vec![7], vec![]));
    }

    #[test]
    fn parses_sequences() {
        assert_eq!(parse_seq("").unwrap(), Vec::<bool>::new());
        assert_eq!(parse_seq("1,0,1").unwrap(), vec![true, false, true]);
        assert_eq!(format_seq(&[true, false, true]), "1,0,1");
        assert!(parse_seq("1,2").unwrap_err().contains("bad decision"));
    }

    #[test]
    fn too_many_decisions_fail_fast() {
        let e = explore("rt.rs", &|| loop {
            d();
        })
        .unwrap_err();
        assert!(e.contains("9 d() calls in one run (limit 8)"), "{e}");
    }

    #[test]
    fn bounded_loop_explores_k_plus_one_runs() {
        let runs = explore("rt.rs", &|| {
            let mut n = 0;
            while n < K_LOOP && d() {
                t(1);
                n += 1;
            }
            t(2);
        })
        .unwrap();
        let m: Vec<_> = runs.iter().map(|r| r.marks.clone()).collect();
        assert_eq!(m, vec![vec![2], vec![1, 2], vec![1, 1, 2]]);
    }

    #[test]
    fn state_leak_is_found() {
        use std::cell::Cell;
        let n = Cell::new(0);
        let e = explore("rt.rs", &|| {
            n.set(n.get() + 1);
            t(n.get());
        })
        .unwrap_err();
        assert!(e.contains("isolation check failed"), "{e}");
    }

    #[test]
    fn outside_a_run_is_an_error() {
        // On this test's own thread no run is active; on a thread of the fixture neither.
        let r = explore("rt.rs", &|| {
            let e = std::thread::spawn(|| t(1)).join();
            assert!(e.is_err());
            t(2);
        })
        .unwrap();
        assert_eq!(r[0].marks, vec![2]);
        assert!(panic::catch_unwind(|| d()).is_err());
    }

    #[test]
    fn a_panic_hook_is_restored_and_silent() {
        // explore() resumes a panic of its own caller, and puts the old hook back.
        let r = panic::catch_unwind(|| explore("rt.rs", &|| panic!("x")).map(|r| r[0].end));
        assert_eq!(r.unwrap().unwrap(), END_PANIC);
    }

    #[test]
    fn driver_output() {
        let args = |a: &[&str]| a.iter().map(|s| s.to_string()).collect::<Vec<_>>();
        let out = driver(&args(&[]), "rt.rs", &|| {
            t(1);
            d();
        })
        .unwrap();
        assert!(out.starts_with("{\"mode\":\"explore\",\"runs\":[{\"acts\":[],\"answered\":[false],\"calls\":[],\"end\":\"return\",\"lines\":["), "{out}");
        assert!(out.contains("\"marks\":[1]},{\"acts\":[],\"answered\":[true]"), "{out}");
        let out = driver(&args(&["--seq", "1"]), "rt.rs", &|| {
            d();
        })
        .unwrap();
        assert_eq!(out, "{\"mode\":\"seq\",\"runs\":[{\"acts\":[],\"answered\":[true],\"calls\":[],\"end\":\"return\",\"lines\":[],\"marks\":[]}]}");
        assert!(driver(&args(&["--seq", "x"]), "rt.rs", &|| {}).is_err());
    }

    // ---- the frame parser and the attribution, on texts captured from this toolchain ----
    // testdata/*.txt are the raw `Backtrace` text that p() saw in testdata/capture_*.rs.txt
    // (fixture.rs calling rt.rs), captured with rustc 1.100.0 on macOS, debug build, debug info.

    const PROBE_T: &str = "fixture::rt::p";
    const DRIVER_T: &str = "fixture::rt::";

    fn captured(name: &str) -> Vec<Frame> {
        let text = std::fs::read_to_string(format!("{}/testdata/{name}.txt", env!("CARGO_MANIFEST_DIR"))).unwrap();
        parse_backtrace(&text).unwrap()
    }

    fn site(name: &str) -> Result<(u32, u32, bool), String> {
        let c = attribute(&captured(name), PROBE_T, DRIVER_T, "fixture.rs", name)?;
        assert!(c.file == "fixture.rs" || c.file.is_empty(), "{c:?}");
        Ok((c.line, c.col, c.via_std))
    }

    #[test]
    fn parses_a_captured_backtrace() {
        let fr = captured("direct");
        assert_eq!(fr[0].symbol, "std::backtrace_rs::backtrace::libunwind::trace");
        assert_eq!((fr[0].line, fr[0].col), (117, 9));
        let at = fr.iter().position(|f| f.symbol == PROBE_T).unwrap();
        assert_eq!((fr[at].file.as_str(), fr[at].line, fr[at].col), ("./rt.rs", 4, 16));
        assert_eq!(fr[at + 1].symbol, "fixture::direct");
        assert_eq!((fr[at + 1].file.as_str(), fr[at + 1].line, fr[at + 1].col), ("./fixture.rs", 5, 5));
        // a frame with no `at` line, and one with a line but no column (precompiled std)
        assert!(captured("entry").iter().any(|f| f.symbol == "___rust_try" && f.line == 0));
    }

    #[test]
    fn unknown_shapes_fail() {
        for bad in ["", "unsupported backtrace", "   0: a\n      at x.rs\n", "   1: a\n", "   0: a\n      at x.rs:1:2\n      at y.rs:3:4\n", "   0: a\n garbage\n"] {
            assert!(parse_backtrace(bad).is_err(), "{bad:?}");
        }
        assert_eq!(parse_backtrace("   0: a\n      at x.rs:1:2\n   1: b\n").unwrap().len(), 2);
        // precompiled std may print a line without a column
        let fr = parse_backtrace("   0: a\n             at /rustc/h/library/core/src/ops/function.rs:250\n").unwrap();
        assert_eq!((fr[0].file.as_str(), fr[0].line, fr[0].col), ("/rustc/h/library/core/src/ops/function.rs", 250, 0));
    }

    #[test]
    fn attributes_the_captured_calls() {
        // line numbers are those of testdata/capture_fixture.rs.txt
        assert_eq!(site("direct"), Ok((61, 5, false)));
        // a closure run by Iterator::map / collect: the site is the nearest fixture frame, via std
        assert_eq!(site("std-map"), Ok((16, 10, true))); // the `.collect()` that drives it, not the `.map(..)`
        assert_eq!(site("std-sort"), Ok((64, 7, true)));
        // drop glue (normal and unwinding) is skipped without via: the line is the end of the scope
        assert_eq!(site("drop").map(|s| (s.0, s.2)), Ok((40, false)));
        assert_eq!(site("drop-unwind").map(|s| s.2), Ok(false));
        // Fn*::call* forwarding and the Box<dyn Fn*> shims are skipped without via
        assert_eq!(site("boxed-fnonce").map(|s| (s.0, s.2)), Ok((50, false)));
        assert_eq!(site("boxed-fn").map(|s| (s.0, s.2)), Ok((52, false)));
        // called by the driver: no site (the driver frame comes before any fixture frame)
        assert_eq!(site("entry"), Ok((0, 0, false)));
    }

    #[test]
    fn skips_the_global_allocator_shim() {
        // A fake backtrace: the callee, the gate (runtime), the shim at the static (fixture line 25), std, then the `Box::new(1)` of the fixture (line 31).
        let text = "   0: fixture::rt::p\n             at ./rt.rs:1:1\n   1: fixture::alloc\n             at ./fixture.rs:12:15\n   2: <fixture::rt::Gate<fixture::Counting> as core::alloc::global::GlobalAlloc>::alloc\n             at ./rt.rs:9:9\n   3: __rustc::__rust_alloc\n             at ./fixture.rs:25:15\n   4: alloc::alloc::alloc\n             at /rustc/h/library/alloc/src/alloc.rs:100\n   5: fixture::fixture\n             at ./fixture.rs:31:13\n";
        let c = attribute(&parse_backtrace(text).unwrap(), PROBE_T, DRIVER_T, "fixture.rs", "fixture.rs:12:15 alloc").unwrap();
        assert_eq!((c.line, c.col, c.via_std), (31, 13, true));
        assert!(is_alloc_shim("__rust_dealloc") && is_alloc_shim("__rustc::__rg_alloc") && !is_alloc_shim("fixture::__rg_alloc_not"));
    }

    #[test]
    fn attribution_fails_instead_of_guessing() {
        let direct = captured("direct");
        let a = |fr: &[Frame], fixture: &str| attribute(fr, PROBE_T, DRIVER_T, fixture, "x");
        // another fixture file name: the callee is not in it
        assert!(a(&direct, "other.rs").unwrap_err().contains("was not called from a function of other.rs"));
        // the probe frame is missing
        assert!(attribute(&direct, "nope::p", DRIVER_T, "fixture.rs", "x").unwrap_err().contains("no frame nope::p"));
        // the callee has no position (what optimized code without line tables looks like)
        let mut fr = direct.clone();
        let at = fr.iter().position(|f| f.symbol == PROBE_T).unwrap();
        fr[at + 1].line = 0;
        assert!(a(&fr, "fixture.rs").is_err());
        // the caller is in the fixture but has no line
        let mut fr = direct.clone();
        fr[at + 2].line = 0;
        assert!(a(&fr, "fixture.rs").unwrap_err().contains("has no line"));
        // nothing above the callee at all
        assert!(a(&direct[..at + 2], "fixture.rs").unwrap_err().contains("no fixture frame and no driver frame"));
        // an unknown std frame sets via; a lookalike of the glue does not hide it
        assert!(is_glue("<fixture::entry as core::ops::function::Fn<()>>::call"));
        assert!(is_glue("<alloc::boxed::Box<dyn FnOnce()> as core::ops::function::FnOnce<()>>::call_once"));
        assert!(is_glue("<fixture::f::{closure#0} as core::ops::function::FnOnce<()>>::call_once::{shim:vtable#0}"));
        assert!(!is_glue("<[i32]>::sort_by::<fixture::sort_cmp>::{closure#0}"));
        assert!(!is_glue("core::iter::adapters::map::map_fold::<&i32, i32, (), fixture::g, core::ops::function::FnOnce>::{closure#0}"));
    }

    #[test]
    fn activations_end_by_guard() {
        // A probe in rt.rs itself: the fixture file is rt.rs, so the callee frame (this test) is in it.
        fn probed(open: bool, fail: bool) {
            let a = p("rt.rs:1:1 probed");
            if open {
                return a.end("return");
            }
            let _g = a.guard();
            if fail {
                panic!("inner");
            }
        }
        let runs = explore("rt.rs", &|| {
            probed(true, false);
            let _ = panic::catch_unwind(|| probed(false, true));
            probed(false, false);
        })
        .unwrap();
        let ends: Vec<_> = runs[0].acts.iter().map(|a| a.end.as_str()).collect();
        assert_eq!(ends, ["return", "panic", "return"]);
        assert_eq!(runs[0].end, END_RETURN);
        assert!(runs[0].calls.iter().all(|c| c.callee == "rt.rs:1:1 probed" && c.file == "rt.rs"));
        // never ended: the run fails, as in Go
        let e = run_seq(&[], "rt.rs", &|| {
            let _ = p("rt.rs:2:2 open");
        })
        .unwrap_err();
        assert!(e.contains("did not end before the run did"), "{e}");
        // an attribution error is not a fixture panic: it fails the run even if the fixture catches panics
        let e = run_seq(&[], "other.rs", &|| {
            let _ = panic::catch_unwind(|| p("x").end("return"));
        })
        .unwrap_err();
        assert!(e.contains("was not called from a function of other.rs"), "{e}");
    }
}
