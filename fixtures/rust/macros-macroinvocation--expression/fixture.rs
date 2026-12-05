use crate::rt::{d, p, t};

// A macro is expanded where it is written, as what the position takes: an expression, statements, items or a pattern. The macros of the other variants say
// `#[collapse_debuginfo(yes)]` (see `MacroRulesDefinition`), so the call that a transcriber writes is found at the invocation. A marker `t(n)` is
// never written in a transcriber: `Location::caller()` in expanded code is the outermost invocation, so the mark would be taken for one of the caller.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:6:4 step");
    t(n);
    n
}

// In expression position the expansion is one expression: it is the value of a `let`, an operand, an argument and a condition.
#[collapse_debuginfo(yes)]
macro_rules! add {
    ($a:expr, $b:expr) => {
        step($a)
            + step($b)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    let x = add!(2, 3);
    if add!(4, 5) > x {
        t(6);
    }
    if d() {
        t(x + add!(7, 8));
    }
    t(9);
}
