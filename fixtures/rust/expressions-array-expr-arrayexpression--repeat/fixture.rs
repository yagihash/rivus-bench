use crate::rt::{p, t};

fn one() -> i32 {
    let _a = p("fixture.rs:3:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:9:4 two");
    t(6);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    // [x; N] evaluates x once and copies the value N times.
    let a = [two(); 3];
    t(100 + a[0] + a[1] + a[2]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_copy() {
    let _a = p("fixture.rs:28:8 flow_copy");
    let _k = 20;
    let a = [source(); 3];
    sink(a[2]);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:35:8 ctrl_1");
    let _k = source();
    let a = [10; 3];
    sink(a[2]);
}
