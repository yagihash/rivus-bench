use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 2;
    }
    if d() {
        n = 5;
    }
    // An arm with alternatives is taken when one of them matches.
    match n {
        0 | 1 => {
            t(2);
        }
        2 | 3 => {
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

pub fn flow_or_arm() {
    let _a = p("fixture.rs:32:8 flow_or_arm");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        1 | 2 => source(),
        _ => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_or_rest() {
    let _a = p("fixture.rs:47:8 flow_or_rest");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        1 | 2 => 10,
        _ => source(),
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:62:8 ctrl_1");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        1 | 2 => 10,
        _ => 20,
    };
    let _u: i64 = source();
    sink(x);
}
