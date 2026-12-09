// Live tests of the thread wrappers: this file plays the part of the fixture.
use rivus_bench_rt::rt::{self, Call};

const F: &str = "threads.rs";

fn child() {
    let _a = rt::p("child").guard();
    rt::t(2);
}

fn child_panics() {
    let _a = rt::p("child_panics").guard();
    rt::t(5);
    panic!("child boom");
}

fn site(calls: &[Call], callee: &str) -> (u32, u32, bool, String) {
    let c = calls.iter().find(|c| c.callee == callee).unwrap_or_else(|| panic!("no call of {callee} in {calls:?}"));
    assert_eq!(c.file, F);
    (c.line, c.col, c.via_std, c.via_entry.clone())
}

#[test]
fn spawn_and_join_merge_the_child_in_order() {
    let spawn_line = std::cell::Cell::new(0);
    let runs = rt::explore(F, &|| {
        let _a = rt::p("main").guard();
        rt::t(1);
        let h = {
            spawn_line.set(line!() + 1);
            rt::spawn(child)
        };
        assert!(h.join().is_ok());
        rt::t(3);
    })
    .unwrap();
    let r = &runs[0];
    assert_eq!(r.marks, vec![1, 2, 3]);
    assert_eq!(r.lines.len(), 3);
    // the child's first frame is attributed to the spawn site, with the std entry
    assert_eq!(site(&r.calls, "child"), (spawn_line.get(), 13, true, "std::thread::spawn".to_string()));
    // activations: the child's entry is its place in the merged marks
    let acts: Vec<_> = r.acts.iter().map(|a| (a.callee.as_str(), a.entry, a.end.as_str())).collect();
    assert_eq!(acts, [("main", 0, "return"), ("child", 1, "return")]);
    assert!(!r.nondeterministic);
    assert!(r.json().contains("\"via\":\"std\",\"via_entry\":\"std::thread::spawn\""), "{}", r.json());
}

#[test]
fn a_panicking_child_keeps_its_marks() {
    let runs = rt::explore(F, &|| {
        rt::t(1);
        let r = rt::spawn(child_panics).join();
        assert!(r.is_err());
        rt::t(3);
    })
    .unwrap();
    assert_eq!(runs[0].marks, vec![1, 5, 3]);
    assert_eq!(runs[0].end, "return");
    assert_eq!(runs[0].acts[0].end, "panic");
}

#[test]
fn scope_joins_at_its_end_in_spawn_order() {
    let runs = rt::explore(F, &|| {
        rt::t(1);
        let v = rt::scope(|s| {
            let h = s.spawn(|| {
                rt::t(2);
                7
            });
            let v = h.join().unwrap();
            s.spawn(child); // joined by the end of the scope
            v
        });
        assert_eq!(v, 7);
        rt::t(3);
    })
    .unwrap();
    let r = &runs[0];
    assert_eq!(r.marks, vec![1, 2, 2, 3]);
    // the first child is joined by hand before the second spawn: one live child at a time
    assert!(!r.nondeterministic);
}

// The closure given to `scope` is called by std, through the wrapper: its first call has the `scope` call as its site.
#[test]
fn the_scope_closure_is_called_from_the_scope_site() {
    let scope_line = std::cell::Cell::new(0);
    let runs = rt::explore(F, &|| {
        let _a = rt::p("main").guard();
        scope_line.set(line!() + 1);
        rt::scope(|_s| {
            let _b = rt::p("body").guard();
            rt::t(2);
        });
    })
    .unwrap();
    let r = &runs[0];
    assert_eq!(site(&r.calls, "body"), (scope_line.get(), 9, true, "std::thread::scope".to_string()));
    assert_eq!(r.acts[0].callee, "main");
}

#[test]
fn scope_end_joins_and_reports_a_panic() {
    let r = rt::run_seq(&[], F, &|| {
        rt::t(1);
        let res = std::panic::catch_unwind(|| {
            rt::scope(|s| {
                s.spawn(child_panics);
            })
        });
        assert!(res.is_err());
        rt::t(3);
    })
    .unwrap();
    assert_eq!(r.marks, vec![1, 5, 3]);
    let c = r.calls.iter().find(|c| c.callee == "child_panics").unwrap();
    assert_eq!((c.via_std, c.via_entry.as_str()), (true, "std::thread::scope"));
}

#[test]
fn two_live_children_mark_the_run_nondeterministic() {
    let r = rt::run_seq(&[], F, &|| {
        let a = rt::spawn(child);
        let b = rt::spawn(child);
        a.join().unwrap();
        b.join().unwrap();
    })
    .unwrap();
    assert!(r.nondeterministic);
    assert_eq!(r.marks, vec![2, 2]);
    assert!(r.json().ends_with("\"nondeterministic\":true}"));
}

#[test]
fn misuse_fails_the_run() {
    let e = rt::run_seq(&[], F, &|| drop(rt::spawn(|| ()))).unwrap_err();
    assert!(e.contains("not joined"), "{e}");
}

// G18: a child answers d() from the spawner's sequence and records its sinks; join hands both back in the order of the code.
#[test]
fn a_child_takes_decisions_and_sinks_in_order() {
    let r = rt::run_seq(&[true, false], F, &|| {
        assert!(rt::d()); // the spawner's first decision
        rt::spawn(|| {
            assert!(!rt::d()); // the child's is the second
            rt::sink(5);
            rt::sink_string("c");
        })
        .join()
        .unwrap();
        rt::sink(6);
        assert!(!rt::d()); // the third, past the sequence
    })
    .unwrap();
    assert_eq!(r.sinks, vec![5, 6]);
    assert_eq!(r.string_sinks, vec!["c".to_string()]);
    assert_eq!(r.answered, vec![true, false, false]);
}

// The child's decisions are the code's order only when nobody else decides meanwhile; otherwise the run fails (no silent answer twice).
#[test]
fn overlapping_decisions_or_sinks_fail_the_run() {
    let e = rt::run_seq(&[true, true], F, &|| {
        let h = rt::spawn(|| {
            rt::d();
        });
        rt::d(); // the spawner decides while the child is live
        h.join().unwrap();
    })
    .unwrap_err();
    assert!(e.contains("took decisions or sinks"), "{e}");
    let e = rt::run_seq(&[], F, &|| {
        let a = rt::spawn(|| {
            rt::d();
        });
        let b = rt::spawn(|| {
            rt::d();
        });
        a.join().unwrap();
        b.join().unwrap();
    })
    .unwrap_err();
    assert!(e.contains("took decisions or sinks"), "{e}");
    let e = rt::run_seq(&[], F, &|| {
        let a = rt::spawn(|| rt::sink(1));
        let b = rt::spawn(|| ());
        a.join().unwrap();
        b.join().unwrap();
    })
    .unwrap_err();
    assert!(e.contains("took decisions or sinks"), "{e}");
}

// A panic of the scope body: std joins the children and rethrows, and the wrapper merges their logs before it goes on.
#[test]
fn a_panicking_scope_body_keeps_the_children_marks() {
    let r = rt::run_seq(&[], F, &|| {
        rt::t(1);
        let res = std::panic::catch_unwind(|| {
            rt::scope(|s| {
                s.spawn(child);
                panic!("body boom");
            })
        });
        assert!(res.is_err());
        rt::t(3);
    })
    .unwrap();
    assert_eq!(r.marks, vec![1, 2, 3]);
    assert!(r.calls.iter().any(|c| c.callee == "child"));
}

// A run that ends in a panic with a child never joined is an error of the run (§2.7), not a quiet loss of its marks.
#[test]
fn a_panic_with_a_live_child_fails_the_run() {
    let e = rt::run_seq(&[], F, &|| {
        let _h = rt::spawn(child);
        panic!("fixture boom");
    })
    .unwrap_err();
    assert!(e.contains("not joined"), "{e}");
}

fn same_name() {
    let _a = rt::p("same").guard();
    rt::spawn(same_name_child).join().unwrap();
}

fn same_name_child() {
    let _a = rt::p("same").guard();
    rt::t(1);
}

// `nested` is per thread: a child entering a function the spawner still has open is not nested (§2.7).
#[test]
fn nested_is_per_thread() {
    let r = rt::run_seq(&[], F, &same_name).unwrap();
    let acts: Vec<_> = r.acts.iter().map(|a| (a.callee.as_str(), a.nested)).collect();
    assert_eq!(acts, [("same", false), ("same", false)]);
}

// The column of the spawn site is the one of the backtrace's call sites: `Location::caller()` gives the start of
// the callee's name for a method call (`s.spawn`) and of the path for a path call (`rt::spawn`).
#[test]
fn the_spawn_column_is_the_call_site_column() {
    let (line_s, line_p) = (std::cell::Cell::new(0), std::cell::Cell::new(0));
    let r = rt::run_seq(&[], F, &|| {
        rt::scope(|s| {
            line_s.set(line!() + 1);
            s.spawn(child);
        });
        line_p.set(line!() + 1);
        rt::spawn(child).join().unwrap();
    })
    .unwrap();
    let cols: Vec<_> = r.calls.iter().filter(|c| c.callee == "child").map(|c| (c.line, c.col)).collect();
    assert_eq!(cols, [(line_s.get(), 15), (line_p.get(), 9)]);
}

// A spawn in another file of a combo fixture (`driver_flows_in` names it): the site keeps the file rustc gave, mapped to the path
// below the fixture's directory. Here this file stands for `carrier.rs` of the fixture `fixture.rs`.
#[test]
fn a_spawn_site_keeps_its_file() {
    fn flow_x() {
        let _a = rt::p("flow_x").guard();
        let h = rt::spawn(child);
        assert!(h.join().is_ok());
    }
    let args: Vec<String> = ["--flows", "1", "--flow-calls"].iter().map(|s| s.to_string()).collect();
    let out = rt::driver_flows_in(&args, "fixture.rs", &["threads.rs"], &|| {}, &[("flow_x", &flow_x)]).unwrap();
    assert!(out.contains("\"file\":\"threads.rs\""), "{out}");
    assert!(out.contains("\"via_entry\":\"std::thread::spawn\""), "{out}");
    assert!(!out.contains("\"file\":\"fixture.rs\""), "{out}");
}
