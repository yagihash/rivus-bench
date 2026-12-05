use crate::rt::{d, p, t};

// Short-circuit: the right operand runs only if the left one does not decide the result. Both operands
// are calls with a mark and a decision of their own.
fn left() -> bool {
    let _a = p("fixture.rs:5:4 left");
    t(4);
    d()
}

fn right() -> bool {
    let _a = p("fixture.rs:11:4 right");
    t(5);
    d()
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    if left()
        || right() {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_left() {
    let _a = p("fixture.rs:33:8 flow_left");
    let a = (source() & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_right() {
    let _a = p("fixture.rs:44:8 flow_right");
    let a = (10 & 1) == 1;
    let b = (source() & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit() {
    let _a = p("fixture.rs:55:8 flow_short_circuit");
    let a = (source() & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:66:8 ctrl_1");
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = source();
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}
