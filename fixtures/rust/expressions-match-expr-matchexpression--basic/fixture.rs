use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    // The arms are tried in order; the last one catches what the others do not.
    match n {
        0 => {
            t(2);
        }
        1 => {
            t(3);
        }
        _ => {
            t(4);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_arm_first() {
    let _a = p("fixture.rs:29:8 flow_arm_first");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => source(),
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_last() {
    let _a = p("fixture.rs:44:8 flow_arm_last");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => source(),
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_select() {
    let _a = p("fixture.rs:59:8 flow_arm_select");
    let c: i64 = if d() {
        source()
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:74:8 ctrl_1");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = source();
    sink(x);
}
