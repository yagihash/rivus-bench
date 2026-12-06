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

use crate::rt::{sink, sink_string, source, source_string};

struct FlCell<T> { v: T }

impl<T> FlCell<T> {
    fn fl_open(self: Box<Self>) -> T { self.v }
}

pub fn flow_field() {
    let _a = p("fixture.rs:35:8 flow_field");
    let a: i64 = source();
    let c = Box::new(FlCell { v: a });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn flow_field_string() {
    let _a = p("fixture.rs:44:8 flow_field_string");
    let a: String = source_string();
    let c = Box::new(FlCell { v: a });
    let u: String = "c20".to_string();
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:53:8 ctrl_1");
    let a: i64 = 10;
    let c = Box::new(FlCell { v: a });
    let u: i64 = source();
    let r = c.fl_open();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:62:8 ctrl_2");
    let a: String = "c10".to_string();
    let c = Box::new(FlCell { v: a });
    let u: String = source_string();
    let r = c.fl_open();
    sink_string(r);
}
