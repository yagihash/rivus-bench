use crate::rt::{d, p, t};

// Two functions of one type: the pointer holds one of them, and the call `f(10)` has the callee that the decision chose.
fn inc(x: i32) -> i32 {
    let _a = p("fixture.rs:4:4 inc");
    t(2);
    x + 1
}

fn dec(x: i32) -> i32 {
    let _a = p("fixture.rs:10:4 dec");
    t(3);
    x - 1
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let mut f: fn(i32) -> i32 = inc;
    if d() {
        f = dec;
    }
    let y = f(10);
    t(100 + y);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn fl_inc(x: i64) -> i64 { x + 1 }
fn fl_dec(x: i64) -> i64 { x - 1 }

pub fn flow_arg() {
    let _a = p("fixture.rs:35:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let f: fn(i64) -> i64 = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:48:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let f: fn(i64) -> i64 = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink(r);
}
