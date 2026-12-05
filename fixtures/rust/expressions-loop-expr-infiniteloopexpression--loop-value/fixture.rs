use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // break carries the value of the loop expression.
    let mut n = 0;
    let v = loop {
        t(2);
        if n >= 2 || d() {
            t(3);
            break n;
        }
        t(4);
        n += 1;
    };
    if v > 0 {
        t(5);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_value_first() {
    let _a = p("fixture.rs:27:8 flow_value_first");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break source();
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_second() {
    let _a = p("fixture.rs:48:8 flow_value_second");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break source();
        }
    };
    sink(x);
}

pub fn flow_value_exit() {
    let _a = p("fixture.rs:69:8 flow_value_exit");
    let k: i64 = if d() || source() < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:90:8 ctrl_1");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = source();
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}
