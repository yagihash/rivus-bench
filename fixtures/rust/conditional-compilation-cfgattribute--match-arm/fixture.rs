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
