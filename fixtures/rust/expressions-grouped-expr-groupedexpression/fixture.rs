use crate::rt::{d, p, t};

// The parentheses make the sum happen before the product: the result is (a + 1) * 2, not a + 2.
fn one() -> i32 {
    let _a = p("fixture.rs:4:4 one");
    t(5);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut a = 3;
    if d() {
        a = 4;
    }
    let r = (a +
        one()) * 2;
    t(100 + r);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_left() {
    let _a = p("fixture.rs:27:8 flow_left");
    let a: i64 = source();
    let b: i64 = 20;
    let _k = 30;
    let r = (a + b) * 2;
    sink(r);
}

pub fn flow_right() {
    let _a = p("fixture.rs:36:8 flow_right");
    let a: i64 = 10;
    let b: i64 = source();
    let _k = 30;
    let r = (a + b) * 2;
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:45:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = source();
    let r = (a + b) * 2;
    sink(r);
}
