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

// `#[macro_use]` on a module keeps its macros in scope after the end of the module (without it they end with it, textually). The name `step` in the
// transcriber is not looked up where the macro is defined (inside the module there is none), but at the invocation.
#[macro_use]
mod defs {
    #[collapse_debuginfo(yes)]
    macro_rules! from_module {
        () => {
            step(2)
        };
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:25:8 fixture");
    t(1);
    let a = from_module!();
    if d() {
        t(a + from_module!());
    }
    t(9);
}
