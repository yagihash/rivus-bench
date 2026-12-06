use crate::rt::{d, p, t};

// `cfg_attr` can carry a `cfg`: `cfg_attr(true, cfg(false))` removes the item, as `cfg(false)` does, and `cfg_attr(false, cfg(false))` keeps it.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:4:4 step");
    t(n);
    n
}

#[cfg_attr(debug_assertions, cfg(any()))]
fn pick() -> i32 {
    let _a = p("fixture.rs:11:4 pick");
    t(2);
    0
}

#[cfg_attr(not(debug_assertions), cfg(any()))]
fn pick() -> i32 {
    let _a = p("fixture.rs:18:4 pick");
    t(3);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let n = pick();
    if d() {
        step(4 + n);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_kept_by_cfg_attr() {
    let _a = p("fixture.rs:38:8 flow_kept_by_cfg_attr");
    #[cfg_attr(debug_assertions, cfg(any()))]
    fn fl_pick() -> i64 {
        let _a = p("fixture.rs:41:8 fl_pick");
        10
    }
    #[cfg_attr(not(debug_assertions), cfg(any()))]
    fn fl_pick() -> i64 {
        let _a = p("fixture.rs:46:8 fl_pick");
        source()
    }
    sink(fl_pick());
}

pub fn flow_kept_by_cfg_attr_string() {
    let _a = p("fixture.rs:53:8 flow_kept_by_cfg_attr_string");
    #[cfg_attr(debug_assertions, cfg(any()))]
    fn fl_pick() -> String {
        let _a = p("fixture.rs:56:8 fl_pick");
        "c10".to_string()
    }
    #[cfg_attr(not(debug_assertions), cfg(any()))]
    fn fl_pick() -> String {
        let _a = p("fixture.rs:61:8 fl_pick");
        source_string()
    }
    sink_string(fl_pick());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:68:8 ctrl_1");
    #[cfg_attr(debug_assertions, cfg(any()))]
    fn fl_pick() -> i64 {
        let _a = p("fixture.rs:71:8 fl_pick");
        source()
    }
    #[cfg_attr(not(debug_assertions), cfg(any()))]
    fn fl_pick() -> i64 {
        let _a = p("fixture.rs:76:8 fl_pick");
        20
    }
    sink(fl_pick());
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:83:8 ctrl_2");
    #[cfg_attr(debug_assertions, cfg(any()))]
    fn fl_pick() -> String {
        let _a = p("fixture.rs:86:8 fl_pick");
        source_string()
    }
    #[cfg_attr(not(debug_assertions), cfg(any()))]
    fn fl_pick() -> String {
        let _a = p("fixture.rs:91:8 fl_pick");
        "c20".to_string()
    }
    sink_string(fl_pick());
}
