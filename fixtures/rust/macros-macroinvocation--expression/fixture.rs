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

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_expr_left() {
    let _a = p("fixture.rs:38:8 flow_expr_left");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = source();
    let y: i64 = 20;
    let u: i64 = 30;
    let r = add!(x, y, u);
    sink(r);
}

pub fn flow_expr_right() {
    let _a = p("fixture.rs:50:8 flow_expr_right");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = source();
    let u: i64 = 30;
    let r = add!(x, y, u);
    sink(r);
}

pub fn flow_expr_left_string() {
    let _a = p("fixture.rs:62:8 flow_expr_left_string");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: String = source_string();
    let y: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = add!(x, y, u);
    sink_string(r);
}

pub fn flow_expr_right_string() {
    let _a = p("fixture.rs:74:8 flow_expr_right_string");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: String = "c10".to_string();
    let y: String = source_string();
    let u: String = "c30".to_string();
    let r = add!(x, y, u);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:86:8 ctrl_1");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = source();
    let r = add!(x, y, u);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:98:8 ctrl_2");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let u: String = source_string();
    let r = add!(x, y, u);
    sink_string(r);
}
