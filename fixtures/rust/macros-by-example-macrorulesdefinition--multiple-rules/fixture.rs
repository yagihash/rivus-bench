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

// The rules are tried in order and the first whose matcher matches the tokens is used; the others are not looked at.
#[collapse_debuginfo(yes)]
macro_rules! pick {
    () => {
        step(2)
    };
    ($a:expr) => {
        step($a)
    };
    ($a:expr, $b:expr) => {
        step($a)
            + step($b)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let a = pick!();
    let b = pick!(3);
    if d() {
        t(a + b + pick!(4, 5));
    }
    t(9);
}
