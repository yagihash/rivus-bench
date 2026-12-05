use crate::rt::{d, p, t};

// `#[collapse_debuginfo]` on a macro says which position the debug info of its expansion has: the invocation (`yes`), or the tokens of the
// transcriber (`no`, which is what a macro has without the attribute). Nothing runs differently; what moves is the site that the backtrace gives
// for the call that the transcriber writes: the invocation `go!(2)` with `yes`, the call `step($n)` in the transcriber with `no`.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:6:4 step");
    t(n);
    n
}

#[collapse_debuginfo(yes)]
macro_rules! go {
    ($n:expr) => {
        step($n)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:19:8 fixture");
    t(1);
    go!(2);
    if d() {
        go!(3);
    }
    t(9);
}
