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
