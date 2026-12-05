use crate::rt::{d, p, t};

// Parameters, a return type and a call that passes arguments.
fn add(a: i32, b: i32) -> i32 {
    let _a = p("fixture.rs:4:4 add");
    t(2);
    a + b
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let s = add(x, 2);
    t(100 + s);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn fl_sub(a: i64, b: i64) -> i64 { a - b }

pub fn flow_arg_first() {
    let _a = p("fixture.rs:28:8 flow_arg_first");
    let a: i64 = source();
    let b: i64 = 20;
    let u: i64 = 30;
    let r = fl_sub(a, b);
    sink(r);
}

pub fn flow_arg_second() {
    let _a = p("fixture.rs:37:8 flow_arg_second");
    let a: i64 = 10;
    let b: i64 = source();
    let u: i64 = 30;
    let r = fl_sub(a, b);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:46:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = source();
    let r = fl_sub(a, b);
    sink(r);
}
