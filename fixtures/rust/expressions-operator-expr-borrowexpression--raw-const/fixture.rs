use crate::rt::{p, t};

// A borrow takes the address of a place and calls nothing, so the fixture only has the borrow, bound to a variable.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let x = 1;
    let _r = &raw const x;
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_read() {
    let _a = p("fixture.rs:16:8 flow_read");
    let x: i64 = source();
    let _k = 20;
    let p = &raw const x;
    let v = unsafe { *p };
    sink(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:25:8 ctrl_1");
    let x: i64 = 10;
    let _k = source();
    let p = &raw const x;
    let v = unsafe { *p };
    sink(v);
}
