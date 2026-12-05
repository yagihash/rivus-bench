use crate::rt::{d, p, t};

// The parameter is an or-pattern in parentheses; the alternatives together cover every value of the type, so the call always binds `x`.
fn take(
    (Ok(x)
    | Err(x)): Result<i32, i32>,
) {
    let _a = p("fixture.rs:4:4 take");
    t(2);
    if x > 1 {
        t(3);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut r: Result<i32, i32> = Ok(1);
    if d() {
        r = Err(2);
    }
    take(r);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn fl_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:30:4 fl_open");
    x
}

pub fn flow_ok_arm() {
    let _a = p("fixture.rs:38:8 flow_ok_arm");
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(source());
    } else {
        v = Err(20);
    }
    let r = fl_open(v);
    sink(r);
}

pub fn flow_err_arm() {
    let _a = p("fixture.rs:51:8 flow_err_arm");
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(10);
    } else {
        v = Err(source());
    }
    let r = fl_open(v);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:64:8 ctrl_1");
    let u: i64 = source();
    let v: Result<i64, i64>;
    if d() {
        v = Ok(10);
    } else {
        v = Err(20);
    }
    let r = fl_open(v);
    sink(r);
}
