use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut a = 1;
    if d() {
        a = 2;
    }
    let x = a + 1;
    t(x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_let_copy() {
    let _a = p("fixture.rs:19:8 flow_let_copy");
    let x: i64 = source();
    let y = x;
    let x: i64 = 20;
    let _u: i64 = 30;
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn flow_let_shadow() {
    let _a = p("fixture.rs:33:8 flow_let_shadow");
    let x: i64 = 10;
    let y = x;
    let x: i64 = source();
    let _u: i64 = 30;
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:47:8 ctrl_1");
    let x: i64 = 10;
    let y = x;
    let x: i64 = 20;
    let _u: i64 = source();
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}
