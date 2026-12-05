use crate::rt::{p, t};

struct S {
    v: i32,
}

impl S {
    // `self: Box<Self>`: the receiver is a box, and `b.m()` moves the box into the call.
    fn m(self: Box<Self>) -> i32 {
        let _a = p("fixture.rs:9:8 m");
        t(5);
        self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let s = Box::new(S { v: 1 });
    let v = s.m();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct FlCell { v: i64 }

impl FlCell {
    fn fl_open(self: Box<Self>) -> i64 { self.v }
}

pub fn flow_field() {
    let _a = p("fixture.rs:35:8 flow_field");
    let c = Box::new(FlCell { v: source() });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:43:8 ctrl_1");
    let c = Box::new(FlCell { v: 10 });
    let u: i64 = source();
    let r = c.fl_open();
    sink(r);
}
