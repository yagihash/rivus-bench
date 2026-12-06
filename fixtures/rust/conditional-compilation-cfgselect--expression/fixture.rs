use crate::rt::{d, p, t};

// `cfg_select!` is a `match` on configuration: its arms are tried in order and the first whose predicate holds is the one that is there (the others
// are removed, not compiled to run); `_` is the arm that always holds. It works in expression and in item position.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:5:4 step");
    t(n);
    n
}

pub fn fixture() {
    let _a = p("fixture.rs:11:8 fixture");
    t(1);
    let n = cfg_select! {
        not(debug_assertions) => step(2),
        all(debug_assertions, not(false)) => step(3),
        _ => step(4),
    };
    if d() {
        step(5 + n);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_selected_arm() {
    let _a = p("fixture.rs:29:8 flow_selected_arm");
    let n: i64 = cfg_select! {
        false => 10,
        true => source(),
        _ => 30,
    };
    sink(n);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:39:8 ctrl_1");
    let n: i64 = cfg_select! {
        false => source(),
        true => 20,
        _ => 30,
    };
    sink(n);
}
