use crate::rt::{p, t};

// A borrow takes the address of a place and calls nothing, so the fixture only has the borrow, bound to a variable.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut x = 1;
    let _r = &raw mut x;
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_read() {
    let _a = p("fixture.rs:16:8 flow_read");
    let mut x: i64 = source();
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { *p };
    unsafe { *p = 20; }
    sink(x ^ seen);
}

pub fn flow_write() {
    let _a = p("fixture.rs:26:8 flow_write");
    let mut x: i64 = 10;
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { *p };
    unsafe { *p = source(); }
    sink(x ^ seen);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:36:8 ctrl_1");
    let mut x: i64 = 10;
    let _k = source();
    let p = &raw mut x;
    let seen = unsafe { *p };
    unsafe { *p = 20; }
    sink(x ^ seen);
}
