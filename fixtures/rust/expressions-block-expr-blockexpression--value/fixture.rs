use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut a = 1;
    if d() {
        a = 2;
    }
    // A block is an expression: its value is the tail expression, which has no `;`. The statements before it run in order.
    let v = {
        t(2);
        let b = a + 1;
        b * 2
    };
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_tail_value() {
    let _a = p("fixture.rs:24:8 flow_tail_value");
    let x: i64 = {
        let _s: i64 = 20;
        source()
    };
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:33:8 ctrl_1");
    let x: i64 = {
        let _s: i64 = source();
        10
    };
    sink(x);
}
