use crate::rt::{p, t};

// A borrow takes the address of a place and calls nothing, so the fixture only has the borrow, bound to a variable.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut x = 1;
    let _r = &mut x;
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_read() {
    let _a = p("fixture.rs:16:8 flow_read");
    let mut x: i64 = source();
    let _k = 30;
    let r = &mut x;
    let v = *r;
    *r = 20;
    sink(v ^ x);
}

pub fn flow_write() {
    let _a = p("fixture.rs:26:8 flow_write");
    let mut x: i64 = 10;
    let _k = 30;
    let r = &mut x;
    let v = *r;
    *r = source();
    sink(v ^ x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:36:8 ctrl_1");
    let mut x: i64 = 10;
    let _k = source();
    let r = &mut x;
    let v = *r;
    *r = 20;
    sink(v ^ x);
}
