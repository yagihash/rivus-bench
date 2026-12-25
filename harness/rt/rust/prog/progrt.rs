// The runtime of the G15 programs, apart from src/rt.rs so that the runtime of the fixtures, and the shared input
// hash of the Rust truth, stay as they are. It uses the public API of rt.rs only and is included by the driver of a program as a module
// of the crate root, next to `mod rt;`, as `progrt`.
//
// A program file calls `source_at("id")` / `source_string_at("id")` where its input is produced and `sink_at("id", v)` /
// `sink_string_at("id", v)` in its outbound layer. The driver of a program is
//
//   progrt::run_prog_driver(&args, &[("req-ok", &prog::req_ok)], &["r-id", "r-name"], &["fakes/box.rs"])
//
// "--flows -1,6" is the pass loop ("--scenarios a,b" picks its scenarios): it writes one JSON document, the same shape as the Go and Dart drivers:
//
//   {"flows":{scenario:{source:[per value: [{"seq":[..],"sinks":[{"id":..,"val":..}]}]]}},"calls":{scenario:[call..]},"called":{scenario:[source..]}}
use super::rt;
use std::cell::{Cell, RefCell};
use std::collections::BTreeSet;
use std::sync::Mutex;

/// The sources that the runs of the scenario under way called, on any thread.
static CALLED: Mutex<BTreeSet<String>> = Mutex::new(BTreeSet::new());

type Rec = (String, String);

thread_local! {
    static ACTIVE: RefCell<String> = RefCell::new(String::new()); // the source of the current pass
    static VALUE: Cell<i64> = const { Cell::new(0) }; // its value
    static IDS: RefCell<Vec<String>> = RefCell::new(vec![]);
    static RECORDS: RefCell<Vec<Rec>> = RefCell::new(vec![]); // what the sinks got in the run under way
    static RUNS: RefCell<Vec<Vec<Rec>>> = RefCell::new(vec![]); // ... in each run of the exploration, the re-run last
    static ERROR: RefCell<Option<String>> = RefCell::new(None);
}

/// The int source of the call site `id`: the pass value in the pass of this source, else the constant 10*(k+1) of the site.
pub fn source_at(id: &str) -> i64 {
    CALLED.lock().unwrap().insert(id.to_string());
    if ACTIVE.with(|a| *a.borrow() == id) {
        return VALUE.with(|v| v.get());
    }
    match IDS.with(|s| s.borrow().iter().position(|x| x == id)) {
        Some(k) => 10 * (k as i64 + 1),
        None => {
            ERROR.with(|e| {
                e.borrow_mut().get_or_insert(format!("prog: source {id:?} is not one of the program's sources"));
            });
            0
        }
    }
}

/// The string form of `source_at`: "src" and the decimal of the value.
pub fn source_string_at(id: &str) -> String {
    format!("src{}", source_at(id))
}

/// Records (id, v) for the sink at call site `id`; the value is the decimal of an int.
pub fn sink_at(id: &str, v: i64) {
    RECORDS.with(|r| r.borrow_mut().push((id.to_string(), v.to_string())));
}

/// `sink_at` for a string.
pub fn sink_string_at(id: &str, v: impl AsRef<str>) {
    RECORDS.with(|r| r.borrow_mut().push((id.to_string(), v.as_ref().to_string())));
}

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

/// Closes the record of a run, also when the run panics.
struct EndRun;
impl Drop for EndRun {
    fn drop(&mut self) {
        let r = RECORDS.with(|r| r.take());
        RUNS.with(|a| a.borrow_mut().push(r));
    }
}

/// Walks all decision sequences of `f` (rt::explore) with what the sinks got in each run; the all-false run is run again last and must
/// agree with the first (the isolation check, which rt::explore makes on the marks and the calls, and this on the sinks). Returns the
/// JSON of the runs and the calls the probes saw.
fn explore(f: &dyn Fn()) -> Result<(String, Vec<rt::Call>), String> {
    RUNS.with(|a| a.borrow_mut().clear());
    let runs = rt::explore("fixture.rs", &|| {
        RECORDS.with(|r| r.borrow_mut().clear());
        let _end = EndRun;
        f();
    })?;
    let recs = RUNS.with(|a| a.take());
    if recs.len() != runs.len() + 1 || recs[0] != recs[recs.len() - 1] {
        return Err("prog: isolation check failed: the all-false run differs between first and last (state leaks between runs)".to_string());
    }
    if let Some(r) = runs.iter().find(|r| r.end == rt::END_PANIC) {
        return Err(format!("the scenario panicked: {}", r.panic.clone().unwrap_or_default()));
    }
    let js: Vec<String> = runs
        .iter()
        .zip(&recs)
        .map(|(r, rec)| {
            let sinks: Vec<String> = rec.iter().map(|(id, v)| format!("{{\"id\":{},\"val\":{}}}", json_string(id), json_string(v))).collect();
            let seq: Vec<&str> = r.answered.iter().map(|&b| if b { "true" } else { "false" }).collect();
            format!("{{\"seq\":[{}],\"sinks\":[{}]}}", seq.join(","), sinks.join(","))
        })
        .collect();
    Ok((format!("[{}]", js.join(",")), runs.into_iter().flat_map(|r| r.calls).collect()))
}

/// The pass loop: for each scenario, each source of `sources` and each value of `vals`, it walks all decision sequences with that source
/// taking the value and every other source its own constant. `sources` are the ids of every source call site of the program.
pub fn run_prog(scenarios: &[(&str, &dyn Fn())], sources: &[&str], vals: &[i64]) -> Result<String, String> {
    let mut ids: Vec<String> = sources.iter().map(|s| s.to_string()).collect();
    ids.sort();
    IDS.with(|s| *s.borrow_mut() = ids.clone());
    let mut ss: Vec<&(&str, &dyn Fn())> = scenarios.iter().collect();
    ss.sort_by_key(|s| s.0);
    let (mut flows, mut calls, mut called) = (vec![], vec![], vec![]);
    for &&(name, f) in &ss {
        let (mut per_source, mut log) = (vec![], Vec::<rt::Call>::new());
        CALLED.lock().unwrap().clear();
        for s in &ids {
            let mut per_value = vec![];
            for &v in vals {
                ACTIVE.with(|a| *a.borrow_mut() = s.clone());
                VALUE.with(|x| x.set(v));
                let (runs, cs) = explore(f).map_err(|e| format!("{name} (source {s} = {v}): {e}"))?;
                if let Some(e) = ERROR.with(|e| e.take()) {
                    return Err(format!("{name} (source {s} = {v}): {e}"));
                }
                per_value.push(runs);
                for c in cs {
                    if !log.contains(&c) {
                        log.push(c);
                    }
                }
            }
            per_source.push(format!("{}:[{}]", json_string(s), per_value.join(",")));
        }
        flows.push(format!("{}:{{{}}}", json_string(name), per_source.join(",")));
        calls.push(format!("{}:[{}]", json_string(name), log.iter().map(rt::Call::json).collect::<Vec<_>>().join(",")));
        let ids_called: Vec<String> = CALLED.lock().unwrap().iter().map(|s| json_string(s)).collect();
        called.push(format!("{}:[{}]", json_string(name), ids_called.join(",")));
    }
    ACTIVE.with(|a| a.borrow_mut().clear());
    Ok(format!("{{\"flows\":{{{}}},\"calls\":{{{}}},\"called\":{{{}}}}}", flows.join(","), calls.join(","), called.join(",")))
}

/// The scenarios that the comma-separated `names` say; a name that is not a scenario is an error.
fn pick<'a>(scenarios: &[(&'a str, &'a dyn Fn())], names: &str) -> Result<Vec<(&'a str, &'a dyn Fn())>, String> {
    names
        .split(',')
        .map(|n| scenarios.iter().find(|s| s.0 == n).copied().ok_or(format!("prog: {n:?} is not a scenario of the program")))
        .collect()
}

/// The driver of a program: "--flows -1,6" runs the pass loop and returns the JSON; "--scenarios a,b" runs only those scenarios. `files` are the program's files besides its main
/// file (`fixture.rs` in the build), as paths below its directory: their frames are the program's.
pub fn run_prog_driver(args: &[String], scenarios: &[(&str, &dyn Fn())], sources: &[&str], files: &[&str]) -> Result<String, String> {
    // rt keeps the extra files of a fixture in a private static, set by the driver of the flow check: run its driver on nothing.
    rt::driver_flows_in(&[], "fixture.rs", files, &|| {}, &[])?;
    match args.iter().position(|a| a == "--flows") {
        Some(i) => {
            let vals = rt::parse_sources(args.get(i + 1).map_or("", |s| s))?;
            match args.iter().position(|a| a == "--scenarios") {
                Some(k) => run_prog(&pick(scenarios, args.get(k + 1).ok_or("prog: --scenarios needs <names>")?)?, sources, &vals),
                None => run_prog(scenarios, sources, &vals),
            }
        }
        None => Err("prog: --flows <values> is required".to_string()),
    }
}
