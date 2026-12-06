use crate::rt::{d, p, t};

// The truth is taken on macOS and checked on linux, so the predicates here are the ones that do not depend on the target: `debug_assertions`
// (fixtures are built in debug), `true`, `false`, and `all`, `any` and `not` of them. `target_os` and the like would change the truth.
// A statement, a `let`, a block and an expression in a call can carry a `cfg`: the one that is false is not there, so its calls do not run
// and the code after it does not see what it declared.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:7:4 step");
    t(n);
    n
}

pub fn fixture() {
    let _a = p("fixture.rs:13:8 fixture");
    t(1);
    #[cfg(debug_assertions)]
    step(2);
    #[cfg(not(debug_assertions))]
    step(3);
    #[cfg(any())]
    let v = step(4);
    #[cfg(all())]
    let v = step(5);
    #[cfg(false)]
    {
        step(6);
    }
    if d() {
        step(v + 3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_kept_statement() {
    let _a = p("fixture.rs:38:8 flow_kept_statement");
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = source();
    sink(v);
}

pub fn flow_kept_statement_string() {
    let _a = p("fixture.rs:47:8 flow_kept_statement_string");
    #[cfg(any())]
    let v: String = "c10".to_string();
    #[cfg(all())]
    let v: String = source_string();
    sink_string(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:56:8 ctrl_1");
    #[cfg(any())]
    let v: i64 = source();
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:65:8 ctrl_2");
    #[cfg(any())]
    let v: String = source_string();
    #[cfg(all())]
    let v: String = "c20".to_string();
    sink_string(v);
}
