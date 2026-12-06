use crate::rt::{d, p, t};

// `cfg_select!` is a `match` on configuration: its arms are tried in order and the first whose predicate holds is the one that is there (the others
// are removed, not compiled to run); `_` is the arm that always holds. It works in expression and in item position.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:5:4 step");
    t(n);
    n
}

cfg_select! {
    not(debug_assertions) => {
        fn pick() -> i32 {
            let _a = p("fixture.rs:13:12 pick");
            t(2);
            0
        }
    }
    debug_assertions => {
        fn pick() -> i32 {
            let _a = p("fixture.rs:20:12 pick");
            t(3);
            1
        }
    }
    _ => {
        fn pick() -> i32 {
            let _a = p("fixture.rs:27:12 pick");
            t(4);
            2
        }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:35:8 fixture");
    t(1);
    let n = pick();
    if d() {
        step(5 + n);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_selected_item() {
    let _a = p("fixture.rs:49:8 flow_selected_item");
    cfg_select! {
        false => {
            fn fl_pick() -> i64 {
                let _a = p("fixture.rs:53:16 fl_pick");
                10
            }
        }
        true => {
            fn fl_pick() -> i64 {
                let _a = p("fixture.rs:59:16 fl_pick");
                source()
            }
        }
        _ => {
            fn fl_pick() -> i64 {
                let _a = p("fixture.rs:65:16 fl_pick");
                0
            }
        }
    }
    sink(fl_pick());
}

pub fn flow_selected_item_string() {
    let _a = p("fixture.rs:74:8 flow_selected_item_string");
    cfg_select! {
        false => {
            fn fl_pick() -> String {
                let _a = p("fixture.rs:78:16 fl_pick");
                "c10".to_string()
            }
        }
        true => {
            fn fl_pick() -> String {
                let _a = p("fixture.rs:84:16 fl_pick");
                source_string()
            }
        }
        _ => {
            fn fl_pick() -> String {
                let _a = p("fixture.rs:90:16 fl_pick");
                String::new()
            }
        }
    }
    sink_string(fl_pick());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:99:8 ctrl_1");
    cfg_select! {
        false => {
            fn fl_pick() -> i64 {
                let _a = p("fixture.rs:103:16 fl_pick");
                source()
            }
        }
        true => {
            fn fl_pick() -> i64 {
                let _a = p("fixture.rs:109:16 fl_pick");
                20
            }
        }
        _ => {
            fn fl_pick() -> i64 {
                let _a = p("fixture.rs:115:16 fl_pick");
                0
            }
        }
    }
    sink(fl_pick());
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:124:8 ctrl_2");
    cfg_select! {
        false => {
            fn fl_pick() -> String {
                let _a = p("fixture.rs:128:16 fl_pick");
                source_string()
            }
        }
        true => {
            fn fl_pick() -> String {
                let _a = p("fixture.rs:134:16 fl_pick");
                "c20".to_string()
            }
        }
        _ => {
            fn fl_pick() -> String {
                let _a = p("fixture.rs:140:16 fl_pick");
                String::new()
            }
        }
    }
    sink_string(fl_pick());
}
