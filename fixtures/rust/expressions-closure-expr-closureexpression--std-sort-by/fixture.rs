use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // sort_by calls the comparator. Two elements need exactly one comparison in every sort algorithm, so the truth does not depend on
    // the sort that std uses.
    let mut v = vec![2, 1];
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:9:15 closure");
        t(2);
        a.cmp(b)
    });
    t(100 + v[0]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_element_first() {
    let _a = p("fixture.rs:22:8 flow_element_first");
    let mut v: [i64; 2] = [source(), 20];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:26:15 closure");
        a.cmp(b)
    });
    let first = v[0];
    sink(first);
}

pub fn flow_element_second() {
    let _a = p("fixture.rs:34:8 flow_element_second");
    let mut v: [i64; 2] = [10, source()];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:38:15 closure");
        a.cmp(b)
    });
    let first = v[0];
    sink(first);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:46:8 ctrl_1");
    let mut v: [i64; 2] = [10, 20];
    let u: i64 = source();
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:50:15 closure");
        a.cmp(b)
    });
    let first = v[0];
    sink(first);
}
