use crate::rt::{d, p, t};

fn lo() -> i32 {
    let _a = p("fixture.rs:3:4 lo");
    t(5);
    1
}

fn hi() -> i32 {
    let _a = p("fixture.rs:9:4 hi");
    t(6);
    3
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    // ..b: no start; the end is not in the range.
    let r = ..(hi() + n);
    t(100 + r.end);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_end() {
    let _a = p("fixture.rs:32:8 flow_end");
    let _k = 20;
    let b: i64 = source();
    let r = ..b;
    sink(r.end);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:40:8 ctrl_1");
    let _k = source();
    let b: i64 = 10;
    let r = ..b;
    sink(r.end);
}
