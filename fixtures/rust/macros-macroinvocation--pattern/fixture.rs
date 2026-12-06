use crate::rt::{d, p, t};

// A macro is expanded where it is written, as what the position takes: an expression, statements, items or a pattern. The macros of the other variants say
// `#[collapse_debuginfo(yes)]` (see `MacroRulesDefinition`), so the call that a transcriber writes is found at the invocation. A marker `t(n)` is
// never written in a transcriber: `Location::caller()` in expanded code is the outermost invocation, so the mark would be taken for one of the caller.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:6:4 step");
    t(n);
    n
}

// In pattern position the expansion is a pattern: no call is written there, and what changes is which arm the value goes to. `low!` writes no call, so it has no
// `#[collapse_debuginfo(yes)]` to need.
macro_rules! low {
    () => {
        0..=2
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let n = if d() { 1 } else { 5 };
    match n {
        low!() => {
            step(2);
        }
        _ => {
            step(3);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_pattern_arm() {
    let _a = p("fixture.rs:39:8 flow_pattern_arm");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = source() & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_string() {
    let _a = p("fixture.rs:53:8 flow_pattern_arm_string");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = source() & 3;
    let y: String = "c20".to_string();
    let r = match n {
        low!(y) => String::new(),
        _ => "mark".to_string(),
    };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:67:8 ctrl_1");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = source();
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:81:8 ctrl_2");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: String = source_string();
    let r = match n {
        low!(y) => String::new(),
        _ => "mark".to_string(),
    };
    sink_string(r);
}
