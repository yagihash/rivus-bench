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
    // The operands are evaluated in the order they are written.
    let tp = (
        two(),
        one(),
        3,
    );
    t(100 + tp.0 * 100 + tp.1 * 10 + tp.2);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_first() {
    let _a = p("fixture.rs:32:8 flow_first");
    let _k = 30;
    let t = (source(), 20);
    sink(t.0 ^ t.1);
}

pub fn flow_second() {
    let _a = p("fixture.rs:39:8 flow_second");
    let _k = 30;
    let t = (10, source());
    sink(t.0 ^ t.1);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:46:8 ctrl_1");
    let _k = source();
    let t = (10, 20);
    sink(t.0 ^ t.1);
}
