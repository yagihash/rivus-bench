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
    // A range pattern is a test on the value, with the ends in the range.
    match n {
        0..=1 => {
            t(2);
        }
        2..=4 => {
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

pub fn flow_range_arm() {
    let _a = p("fixture.rs:32:8 flow_range_arm");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => source(),
        _ => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_rest() {
    let _a = p("fixture.rs:47:8 flow_range_rest");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => 10,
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
        0..=2 => 10,
        _ => 20,
    };
    let _u: i64 = source();
    sink(x);
}
