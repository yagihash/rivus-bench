use crate::rt::{d, p, t};

// The truth is taken on macOS and checked on linux, so the predicates here are the ones that do not depend on the target: `debug_assertions`
// (fixtures are built in debug), `true`, `false`, and `all`, `any` and `not` of them. `target_os` and the like would change the truth.
// An arm of a `match` with a false `cfg` is not an arm: its pattern does not match and its body is not there.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:6:4 step");
    t(n);
    n
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let n = if d() { 1 } else { 2 };
    match n {
        #[cfg(not(debug_assertions))]
        1 => {
            step(3);
        }
        #[cfg(debug_assertions)]
        1 => {
            step(4);
        }
        #[cfg(any())]
        _ => {
            step(5);
        }
        _ => {
            step(6);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_kept_arm() {
    let _a = p("fixture.rs:40:8 flow_kept_arm");
    let n: i64 = 1;
    let r: i64 = match n {
        #[cfg(any())]
        1 => 10,
        #[cfg(all())]
        1 => source(),
        _ => 0,
    };
    sink(r);
}

pub fn flow_kept_arm_string() {
    let _a = p("fixture.rs:53:8 flow_kept_arm_string");
    let n: i64 = 1;
    let r: String = match n {
        #[cfg(any())]
        1 => "c10".to_string(),
        #[cfg(all())]
        1 => source_string(),
        _ => String::new(),
    };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:66:8 ctrl_1");
    let n: i64 = 1;
    let r: i64 = match n {
        #[cfg(any())]
        1 => source(),
        #[cfg(all())]
        1 => 20,
        _ => 0,
    };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:79:8 ctrl_2");
    let n: i64 = 1;
    let r: String = match n {
        #[cfg(any())]
        1 => source_string(),
        #[cfg(all())]
        1 => "c20".to_string(),
        _ => String::new(),
    };
    sink_string(r);
}
