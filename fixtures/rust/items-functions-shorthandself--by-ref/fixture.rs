use crate::rt::{p, t};

struct S {
    v: i32,
}

impl S {
    fn m(&self) -> i32 {
        let _a = p("fixture.rs:8:8 m");
        t(5);
        self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let s = S { v: 1 };
    let v = s.m();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct FlCell { v: i64 }

impl FlCell {
    fn fl_get(&self) -> i64 { self.v }
}

pub fn flow_field() {
    let _a = p("fixture.rs:34:8 flow_field");
    let c = FlCell { v: source() };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:42:8 ctrl_1");
    let c = FlCell { v: 10 };
    let u: i64 = source();
    let r = c.fl_get();
    sink(r);
}
