use crate::rt::{d, p, t};

// A macro is expanded where it is written, as what the position takes: an expression, statements, items or a pattern. The macros of the other variants say
// `#[collapse_debuginfo(yes)]` (see `MacroRulesDefinition`), so the call that a transcriber writes is found at the invocation. A marker `t(n)` is
// never written in a transcriber: `Location::caller()` in expanded code is the outermost invocation, so the mark would be taken for one of the caller.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:6:4 step");
    t(n);
    n
}

// In statement position the expansion is any number of statements, and the three delimiters are all allowed: with braces the invocation is a
// statement without a `;`.
#[collapse_debuginfo(yes)]
macro_rules! both {
    ($a:expr, $b:expr) => {
        step($a);
        step($b);
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    both!(2, 3);
    both![4, 5];
    both! { 6, 7 }
    if d() {
        both!(10, 11);
    }
    t(9);
}
