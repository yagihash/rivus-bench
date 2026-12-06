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

use crate::rt::{sink, sink_string, source, source_string};

struct FlCell<T> { v: T }

impl<T: Clone> FlCell<T> {
    fn fl_get(&self) -> T {
        let _a = p("fixture.rs:31:8 FlCell::fl_get");
        self.v.clone()
    }
}

pub fn flow_field() {
    let _a = p("fixture.rs:37:8 flow_field");
    let c = FlCell { v: source() };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn flow_field_string() {
    let _a = p("fixture.rs:45:8 flow_field_string");
    let c = FlCell { v: source_string() };
    let u: String = "c20".to_string();
    let r = c.fl_get();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:53:8 ctrl_1");
    let c = FlCell { v: 10 };
    let u: i64 = source();
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:61:8 ctrl_2");
    let c = FlCell { v: "c10".to_string() };
    let u: String = source_string();
    let r = c.fl_get();
    sink_string(r);
}
