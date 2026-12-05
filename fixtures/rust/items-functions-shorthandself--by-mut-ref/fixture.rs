use crate::rt::{p, t};

struct S {
    v: i32,
}

impl S {
    fn m(&mut self) -> i32 {
        let _a = p("fixture.rs:8:8 m");
        t(5);
        self.v += 1;
        self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let mut s = S { v: 1 };
    let v = s.m();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct FlCell { v: i64 }

impl FlCell {
    fn fl_add(&mut self, n: i64) { self.v += n; }
}

pub fn flow_field() {
    let _a = p("fixture.rs:35:8 flow_field");
    let mut c = FlCell { v: source() };
    let n: i64 = 20;
    let u: i64 = 30;
    c.fl_add(n);
    sink(c.v);
}

pub fn flow_arg() {
    let _a = p("fixture.rs:44:8 flow_arg");
    let mut c = FlCell { v: 10 };
    let n: i64 = source();
    let u: i64 = 30;
    c.fl_add(n);
    sink(c.v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:53:8 ctrl_1");
    let mut c = FlCell { v: 10 };
    let n: i64 = 20;
    let u: i64 = source();
    c.fl_add(n);
    sink(c.v);
}
