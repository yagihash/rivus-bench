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
    // The elements are evaluated in the order they are written.
    let a = [
        two(),
        one(),
    ];
    t(100 + a[0] * 10 + a[1]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_first() {
    let _a = p("fixture.rs:31:8 flow_first");
    let _k = 30;
    let a = [source(), 20];
    sink(a[0] ^ a[1]);
}

pub fn flow_second() {
    let _a = p("fixture.rs:38:8 flow_second");
    let _k = 30;
    let a = [10, source()];
    sink(a[0] ^ a[1]);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:45:8 ctrl_1");
    let _k = source();
    let a = [10, 20];
    sink(a[0] ^ a[1]);
}
