use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    if d() {
        t(2);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_if_then() {
    let _a = p("fixture.rs:16:8 flow_if_then");
    let x: i64 = if d() || 30 < 0 {
        source()
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_else() {
    let _a = p("fixture.rs:27:8 flow_if_else");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        source()
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond() {
    let _a = p("fixture.rs:38:8 flow_if_cond");
    let x: i64 = if d() || source() < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:49:8 ctrl_1");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = source();
    sink(x);
}
