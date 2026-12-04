// The runtime of the generated Rust fixtures and their driver (docs/DESIGN.md §2.1, §2.2,
// §2.4). std only, no crates. It is one file that a fixture includes as `mod rt;`.
//
// The state is per thread (`thread_local!`) and lives for one run. A fixture that spawns a
// thread and calls `t()` or `d()` there gets an error (outside a run), never a lost mark.
//
// The driver writes one JSON document, the shape of the Go and Dart drivers:
//
//   {"mode":"explore"|"seq","runs":[{"answered":[..],"end":"return"|"panic","lines":[..],"marks":[..]}]}
//
// "lines" are the fixture lines of the t() calls, parallel to "marks".

use std::any::Any;
use std::cell::RefCell;
use std::panic::{self, AssertUnwindSafe};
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
}

thread_local! {
    static STATE: RefCell<State> = RefCell::new(State::default());
    // The message of the last panic of this thread, written by the driver's hook.
    static PANIC: RefCell<Option<String>> = const { RefCell::new(None) };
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
    /// The decision sequence the run really answered.
    pub answered: Vec<bool>,
    pub end: &'static str,
    /// The message of the panic that ended the run, if it had one.
    pub panic: Option<String>,
}

impl Run {
    pub fn json(&self) -> String {
        let nums = |v: &[String]| format!("[{}]", v.join(","));
        let answered: Vec<String> = self.answered.iter().map(|b| b.to_string()).collect();
        let lines: Vec<String> = self.lines.iter().map(|n| n.to_string()).collect();
        let marks: Vec<String> = self.marks.iter().map(|n| n.to_string()).collect();
        format!(
            "{{\"answered\":{},\"end\":\"{}\",\"lines\":{},\"marks\":{}}}",
            nums(&answered), self.end, nums(&lines), nums(&marks)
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

fn run_once(prefix: &[bool], f: &dyn Fn()) -> Result<Run, String> {
    STATE.with(|s| *s.borrow_mut() = State { active: true, seq: prefix.to_vec(), ..State::default() });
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
    let mut answered = vec![false; s.count];
    answered[..prefix.len().min(s.count)].copy_from_slice(&prefix[..prefix.len().min(s.count)]);
    Ok(Run { marks: s.marks, lines: s.lines, answered, end, panic })
}

/// Runs `f` once with `prefix` as the decision sequence (the fresh_process path).
pub fn run_seq(prefix: &[bool], f: &dyn Fn()) -> Result<Run, String> {
    with_hook(|| run_once(prefix, f))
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
pub fn explore(f: &dyn Fn()) -> Result<Vec<Run>, String> {
    with_hook(|| {
        fn walk(prefix: &[bool], f: &dyn Fn(), runs: &mut Vec<Run>) -> Result<(), String> {
            let r = run_once(prefix, f)?;
            let answered = r.answered.clone();
            runs.push(r);
            for i in prefix.len()..answered.len() {
                let mut child = answered[..i].to_vec();
                child.push(true);
                walk(&child, f, runs)?;
            }
            Ok(())
        }
        let mut runs = vec![];
        walk(&[], f, &mut runs)?;
        if runs[0] != run_once(&[], f)? {
            return Err("rt: isolation check failed: the all-false run differs between first and last \
                (state leaks between runs, in marks; mark the fixture fresh_process)"
                .to_string());
        }
        Ok(runs)
    })
}

/// The driver: explores, or runs one sequence given as `--seq 1,0,1`. It returns the JSON
/// document (no trailing newline); an error is for stderr, exit status 1.
pub fn driver(args: &[String], entry: &dyn Fn()) -> Result<String, String> {
    let (mode, runs) = match args.iter().position(|a| a == "--seq") {
        Some(i) => ("seq", vec![run_seq(&parse_seq(args.get(i + 1).map_or("", |s| s))?, entry)?]),
        None => ("explore", explore(entry)?),
    };
    let runs: Vec<String> = runs.iter().map(Run::json).collect();
    Ok(format!("{{\"mode\":\"{mode}\",\"runs\":[{}]}}", runs.join(",")))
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

    fn summary(runs: &[Run]) -> Vec<(String, &'static str, Vec<i32>)> {
        runs.iter().map(|r| (format_seq(&r.answered), r.end, r.marks.clone())).collect()
    }

    #[test]
    fn explores_depth_first() {
        let runs = explore(&fixture).unwrap();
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
        let r = run_seq(&parse_seq("1,1").unwrap(), &fixture).unwrap();
        assert_eq!((r.end, r.marks, r.answered), (END_PANIC, vec![1, 2], vec![true, true]));
        // a prefix longer than what the run asks is cut to what it answered
        let r = run_seq(&[true, true, true, true], &|| t(7)).unwrap();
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
        let e = explore(&|| loop {
            d();
        })
        .unwrap_err();
        assert!(e.contains("9 d() calls in one run (limit 8)"), "{e}");
    }

    #[test]
    fn bounded_loop_explores_k_plus_one_runs() {
        let runs = explore(&|| {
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
        let e = explore(&|| {
            n.set(n.get() + 1);
            t(n.get());
        })
        .unwrap_err();
        assert!(e.contains("isolation check failed"), "{e}");
    }

    #[test]
    fn outside_a_run_is_an_error() {
        // On this test's own thread no run is active; on a thread of the fixture neither.
        let r = explore(&|| {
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
        let r = panic::catch_unwind(|| explore(&|| panic!("x")).map(|r| r[0].end));
        assert_eq!(r.unwrap().unwrap(), END_PANIC);
    }

    #[test]
    fn driver_output() {
        let args = |a: &[&str]| a.iter().map(|s| s.to_string()).collect::<Vec<_>>();
        let out = driver(&args(&[]), &|| {
            t(1);
            d();
        })
        .unwrap();
        assert!(out.starts_with("{\"mode\":\"explore\",\"runs\":[{\"answered\":[false],\"end\":\"return\",\"lines\":["), "{out}");
        assert!(out.contains("\"marks\":[1]},{\"answered\":[true]"), "{out}");
        let out = driver(&args(&["--seq", "1"]), &|| {
            d();
        })
        .unwrap();
        assert_eq!(out, "{\"mode\":\"seq\",\"runs\":[{\"answered\":[true],\"end\":\"return\",\"lines\":[],\"marks\":[]}]}");
        assert!(driver(&args(&["--seq", "x"]), &|| {}).is_err());
    }
}
