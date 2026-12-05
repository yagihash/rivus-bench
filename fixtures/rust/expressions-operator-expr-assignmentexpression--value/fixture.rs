use crate::rt::{d, p, t};

// `=` stores the value of the right operand, which is evaluated first, in the place of the left one.
fn value() -> i32 {
    let _a = p("fixture.rs:4:4 value");
    t(5);
    7
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut x = 6;
    if d() {
        x = 8;
    }
    t(x);
    x =
        value();
    t(100 + x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_assign() {
    let _a = p("fixture.rs:28:8 flow_assign");
    let mut x: i64 = 10;
    let w = x;
    x = source();
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:36:8 ctrl_1");
    let mut x: i64 = source();
    let w = x;
    x = 20;
    sink(x);
}
