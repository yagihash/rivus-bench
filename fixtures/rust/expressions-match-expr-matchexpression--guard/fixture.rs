use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    let mut m = 0;
    if d() {
        m = 1;
    }
    // A guard that is false falls on to the next arm, in the end to `_`.
    match n {
        1 if m > 0 => {
            t(2);
        }
        1 => {
            t(3);
        }
        0 if m > 0 => {
            t(4);
        }
        _ => {
            t(5);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_guard_pass() {
    let _a = p("fixture.rs:36:8 flow_guard_pass");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => source(),
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_fail() {
    let _a = p("fixture.rs:51:8 flow_guard_fail");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => source(),
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_cond() {
    let _a = p("fixture.rs:66:8 flow_guard_cond");
    let g: i64 = if d() {
        source()
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:81:8 ctrl_1");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = source();
    sink(x);
}
