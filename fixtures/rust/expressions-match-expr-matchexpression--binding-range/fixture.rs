use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 2;
    }
    if d() {
        n = 3;
    }
    // `small @ 1..=3` binds the matched value to a name and tests the sub-pattern on it.
    match n {
        small @ 1..=3 => {
            t(2);
            if small > 2 {
                t(3);
            }
        }
        _ => {
            t(4);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_range_value() {
    let _a = p("fixture.rs:32:8 flow_range_value");
    let x: i64 = match source() {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_other() {
    let _a = p("fixture.rs:42:8 flow_range_other");
    let x: i64 = match 20 {
        n @ 100.. => n,
        _ => source(),
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:52:8 ctrl_1");
    let x: i64 = match 20 {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = source();
    sink(x);
}
