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

// `#[macro_export]` puts the macro at the root of the crate, whatever module it is defined in, and a path can name it: `crate::exported!()` is the
// same macro as `exported!()`.
#[macro_export]
#[collapse_debuginfo(yes)]
macro_rules! exported {
    () => {
        step(2)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let a = crate::exported!();
    if d() {
        t(a + exported!());
    }
    t(9);
}
