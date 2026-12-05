use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Declared without a value: it has to be assigned once on every path before it is read.
    let x;
    if d() {
        x = 2;
    } else {
        x = 3;
    }
    t(x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_init_then() {
    let _a = p("fixture.rs:21:8 flow_init_then");
    let x: i64;
    if d() || 30 < 0 {
        x = source();
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_else() {
    let _a = p("fixture.rs:33:8 flow_init_else");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = source();
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_cond() {
    let _a = p("fixture.rs:45:8 flow_init_cond");
    let x: i64;
    if d() || source() < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:57:8 ctrl_1");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = source();
    sink(x);
}
