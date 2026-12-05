use crate::rt::{d, p, t};

// The truth is taken on macOS and checked on linux, so the predicates here are the ones that do not depend on the target: `debug_assertions`
// (fixtures are built in debug), `true`, `false`, and `all`, `any` and `not` of them. `target_os` and the like would change the truth.
// `cfg!` is the same predicate as a bool in an expression: both branches are compiled and type-checked, and the value decides which runs
// (the code of the false one stays in the program, unlike `#[cfg]`, which removes it).
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:7:4 step");
    t(n);
    n
}

pub fn fixture() {
    let _a = p("fixture.rs:13:8 fixture");
    t(1);
    if cfg!(debug_assertions) {
        step(2);
    } else {
        step(3);
    }
    if cfg!(all(debug_assertions, not(true))) {
        step(4);
    }
    if d() && cfg!(any(false, debug_assertions)) {
        step(5);
    }
    t(9);
}
