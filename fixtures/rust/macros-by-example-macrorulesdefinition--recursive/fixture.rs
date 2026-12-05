use crate::rt::{d, p, t};

// The macros of these fixtures say `#[collapse_debuginfo(yes)]`: the debug info of what they expand to is the invocation, so the call that the
// transcriber writes is found by the backtrace at the invocation site (`name!(`), where no call is written: the kind `macro-expansion`.
// Without the attribute the site is the call's own tokens in the transcriber (`CollapseDebuginfoAttribute#no`). Calls in the arguments of an
// invocation keep their own position, and are explicit calls.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:7:4 step");
    t(n);
    n
}

// A transcriber can invoke a macro, itself included, and the expansion goes on until nothing is left to expand: the three invocations of `walk!`
// give the calls of one expression, in the order of the arguments.
#[collapse_debuginfo(yes)]
macro_rules! walk {
    ($n:expr) => {
        step($n)
    };
    ($n:expr, $($rest:expr),+) => {
        step($n) + walk!($($rest),+)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:25:8 fixture");
    t(1);
    let s = walk!(2, 3, 4);
    if d() {
        t(s + walk!(5));
    }
    t(9);
}
