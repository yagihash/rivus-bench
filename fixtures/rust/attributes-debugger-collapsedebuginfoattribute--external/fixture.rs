use crate::rt::{d, p, t};
use ext::from_crate;

// `#[collapse_debuginfo]` on a macro says which position the debug info of its expansion has: the invocation (`yes`), or the tokens of the
// transcriber (`no`, which is what a macro has without the attribute). Nothing runs differently; what moves is the site that the backtrace gives
// for the call that the transcriber writes: the invocation `go!(2)` with `yes`, the call `step($n)` in the transcriber with `no`.
// `external` is `yes` for a macro that is defined in another crate and `no` for one of this crate: the crate `ext/` of this fixture has the macro
// `from_crate!`, which says `external` and is collapsed here, and `go!` of this file says it too and is not.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:9:4 step");
    t(n);
    n
}

#[collapse_debuginfo(external)]
macro_rules! go {
    ($n:expr) => {
        step($n)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    go!(2);
    from_crate!(step, 4);
    if d() {
        go!(3);
    }
    t(9);
}

