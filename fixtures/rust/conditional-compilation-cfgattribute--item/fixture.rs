use crate::rt::{d, p, t};

// The truth is taken on macOS and checked on linux, so the predicates here are the ones that do not depend on the target: `debug_assertions`
// (fixtures are built in debug), `true`, `false`, and `all`, `any` and `not` of them. `target_os` and the like would change the truth.
// An item with a `cfg` that is false is removed before anything else sees it: two functions with the same name are one function, and a call
// goes to the one that is left. Each predicate form is a pair of functions.
#[cfg(debug_assertions)]
fn option() -> i32 {
    let _a = p("fixture.rs:8:4 option");
    t(2);
    1
}

#[cfg(not(debug_assertions))]
fn option() -> i32 {
    let _a = p("fixture.rs:15:4 option");
    t(3);
    0
}

#[cfg(all(debug_assertions, any(false, not(false))))]
fn nested() -> i32 {
    let _a = p("fixture.rs:22:4 nested");
    t(4);
    1
}

#[cfg(any(false, all(true, not(true))))]
fn nested() -> i32 {
    let _a = p("fixture.rs:29:4 nested");
    t(5);
    0
}

pub fn fixture() {
    let _a = p("fixture.rs:35:8 fixture");
    t(1);
    let a = option();
    let b = nested();
    if d() {
        t(6 + a + b);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_kept_item() {
    let _a = p("fixture.rs:50:8 flow_kept_item");
    #[cfg(any())]
    fn fl_pick() -> i64 {
        let _a = p("fixture.rs:53:8 fl_pick");
        10
    }
    #[cfg(all())]
    fn fl_pick() -> i64 {
        let _a = p("fixture.rs:58:8 fl_pick");
        source()
    }
    sink(fl_pick());
}

pub fn flow_kept_item_string() {
    let _a = p("fixture.rs:65:8 flow_kept_item_string");
    #[cfg(any())]
    fn fl_pick() -> String {
        let _a = p("fixture.rs:68:8 fl_pick");
        "c10".to_string()
    }
    #[cfg(all())]
    fn fl_pick() -> String {
        let _a = p("fixture.rs:73:8 fl_pick");
        source_string()
    }
    sink_string(fl_pick());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:80:8 ctrl_1");
    #[cfg(any())]
    fn fl_pick() -> i64 {
        let _a = p("fixture.rs:83:8 fl_pick");
        source()
    }
    #[cfg(all())]
    fn fl_pick() -> i64 {
        let _a = p("fixture.rs:88:8 fl_pick");
        20
    }
    sink(fl_pick());
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:95:8 ctrl_2");
    #[cfg(any())]
    fn fl_pick() -> String {
        let _a = p("fixture.rs:98:8 fl_pick");
        source_string()
    }
    #[cfg(all())]
    fn fl_pick() -> String {
        let _a = p("fixture.rs:103:8 fl_pick");
        "c20".to_string()
    }
    sink_string(fl_pick());
}
