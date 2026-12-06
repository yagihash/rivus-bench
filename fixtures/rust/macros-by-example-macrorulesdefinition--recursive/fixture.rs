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

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_recur_first() {
    let _a = p("fixture.rs:39:8 flow_recur_first");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = source();
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn flow_recur_second() {
    let _a = p("fixture.rs:54:8 flow_recur_second");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = source();
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn flow_recur_last() {
    let _a = p("fixture.rs:69:8 flow_recur_last");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = source();
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn flow_recur_first_string() {
    let _a = p("fixture.rs:84:8 flow_recur_first_string");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: String = source_string();
    let y: String = "c20".to_string();
    let z: String = "c30".to_string();
    let u: String = "c40".to_string();
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink_string(r);
}

pub fn flow_recur_second_string() {
    let _a = p("fixture.rs:99:8 flow_recur_second_string");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: String = "c10".to_string();
    let y: String = source_string();
    let z: String = "c30".to_string();
    let u: String = "c40".to_string();
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink_string(r);
}

pub fn flow_recur_last_string() {
    let _a = p("fixture.rs:114:8 flow_recur_last_string");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let z: String = source_string();
    let u: String = "c40".to_string();
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:129:8 ctrl_1");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = source();
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:144:8 ctrl_2");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let z: String = "c30".to_string();
    let u: String = source_string();
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink_string(r);
}
