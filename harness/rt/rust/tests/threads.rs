// Live tests of the thread wrappers (docs/DESIGN.md §2.7): this file plays the part of the fixture.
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
    let e = rt::run_seq(&[], F, &|| {
        rt::spawn(|| {
            rt::d();
        })
        .join()
        .unwrap();
    })
    .unwrap_err();
    assert!(e.contains("d() called on a spawned thread"), "{e}");
    let e = rt::run_seq(&[], F, &|| drop(rt::spawn(|| ()))).unwrap_err();
    assert!(e.contains("not joined"), "{e}");
}
