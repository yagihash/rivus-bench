// Live tests of the call probe: this file plays the part of the fixture (`probe.rs`), the
// library crate is the runtime. Debug build, debug info on, `RUST_BACKTRACE` not set.
use rivus_bench_rt::rt::{self, Call};

const F: &str = "probe.rs";

fn call<'a>(calls: &'a [Call], callee: &str) -> &'a Call {
    calls.iter().find(|c| c.callee == callee).unwrap_or_else(|| panic!("no call of {callee} in {calls:?}"))
}

#[inline(always)]
fn inlined() {
    let _a = rt::p("inlined").guard();
}

fn direct() {
    let _a = rt::p("direct").guard();
}

struct D;
impl Drop for D {
    fn drop(&mut self) {
        let _a = rt::p("drop").guard();
    }
}

fn cmp(a: &i32, b: &i32) -> std::cmp::Ordering {
    let _a = rt::p("cmp").guard();
    a.cmp(b)
}

fn boxed_fn() {
    let f: Box<dyn Fn()> = Box::new(|| {
        let _a = rt::p("boxed").guard();
    });
    f();
}

fn body() {
    let _a = rt::p("body").guard();
    direct();
    inlined();
    {
        let _d = D;
    }
    let mut v = [2, 1];
    v.sort_by(cmp);
    boxed_fn();
}

#[test]
fn probes_attribute_calls() {
    let runs = rt::explore(F, &body).unwrap();
    assert_eq!(runs.len(), 1);
    let calls = &runs[0].calls;
    // called by the driver: no site
    assert_eq!(call(calls, "body"), &Call { callee: "body".into(), file: "".into(), line: 0, col: 0, via_std: false, via_entry: String::new() });
    // an explicit call: the line of `direct();` and the column of the callee name
    let c = call(calls, "direct");
    assert_eq!((c.file.as_str(), c.line, c.col, c.via_std), (F, 41, 5, false));
    // #[inline(always)] does not move the frame: debug info keeps the inlined frame
    let c = call(calls, "inlined");
    assert_eq!((c.line, c.col, c.via_std), (42, 5, false));
    // Drop::drop from the drop glue: the closing brace of the scope, not via std
    let c = call(calls, "drop");
    assert_eq!((c.line, c.col, c.via_std), (45, 5, false));
    // a comparator run by sort_by: the sort_by call, via std
    let c = call(calls, "cmp");
    assert_eq!((c.line, c.via_std), (47, true));
    // Box<dyn Fn> forwarding is glue: the call `f()`
    let c = call(calls, "boxed");
    assert_eq!((c.line, c.col, c.via_std), (36, 5, false));
    // every activation ended by its guard
    assert!(runs[0].acts.iter().all(|a| a.end == "return"));
}

#[test]
fn a_wrong_fixture_name_fails_the_run() {
    let e = rt::explore("elsewhere.rs", &body).unwrap_err();
    assert!(e.contains("was not called from a function of elsewhere.rs"), "{e}");
}
