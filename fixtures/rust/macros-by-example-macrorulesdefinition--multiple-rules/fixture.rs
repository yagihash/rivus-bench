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

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_rule_left() {
    let _a = p("fixture.rs:43:8 flow_rule_left");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = source();
    let y: i64 = 20;
    let u: i64 = 30;
    let other = pick!(u);
    let r = pick!(x, y);
    sink(r);
}

pub fn flow_rule_right() {
    let _a = p("fixture.rs:58:8 flow_rule_right");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = source();
    let u: i64 = 30;
    let other = pick!(u);
    let r = pick!(x, y);
    sink(r);
}

pub fn flow_rule_left_string() {
    let _a = p("fixture.rs:73:8 flow_rule_left_string");
    macro_rules! pick {
        () => { String::new() };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: String = source_string();
    let y: String = "c20".to_string();
    let u: String = "c30".to_string();
    let other = pick!(u);
    let r = pick!(x, y);
    sink_string(r);
}

pub fn flow_rule_right_string() {
    let _a = p("fixture.rs:88:8 flow_rule_right_string");
    macro_rules! pick {
        () => { String::new() };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: String = "c10".to_string();
    let y: String = source_string();
    let u: String = "c30".to_string();
    let other = pick!(u);
    let r = pick!(x, y);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:103:8 ctrl_1");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = source();
    let other = pick!(u);
    let r = pick!(x, y);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:118:8 ctrl_2");
    macro_rules! pick {
        () => { String::new() };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let u: String = source_string();
    let other = pick!(u);
    let r = pick!(x, y);
    sink_string(r);
}
