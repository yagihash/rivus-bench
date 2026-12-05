use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut tp = ((1, 2), 3);
    if d() {
        tp.0.1 = 5;
    }
    // A position selects an element of a tuple; it can be repeated for a nested tuple.
    let v = tp.0.1 + tp.1;
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_read() {
    let _a = p("fixture.rs:20:8 flow_read");
    let mut t = (source(), 20);
    t.1 = 30;
    sink(t.0 ^ t.1);
}

pub fn flow_write() {
    let _a = p("fixture.rs:27:8 flow_write");
    let mut t = (10, 20);
    t.1 = source();
    sink(t.0 ^ t.1);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:34:8 ctrl_1");
    let mut t = (10, source());
    t.1 = 30;
    sink(t.0 ^ t.1);
}
