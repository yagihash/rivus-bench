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

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:31:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:37:8 acc");
        format!("{}{}", self, v)
    }
}

struct FlCell<T> { v: T }

impl<T: Acc> FlCell<T> {
    fn fl_add(&mut self, n: T) {
        let _a = p("fixture.rs:46:8 FlCell::fl_add");
        let o = std::mem::take(&mut self.v);
        self.v = o.acc(&n);
    }
}

pub fn flow_field() {
    let _a = p("fixture.rs:53:8 flow_field");
    let mut c = FlCell { v: source() };
    let n: i64 = 20;
    let u: i64 = 30;
    c.fl_add(n);
    sink(c.v.clone());
}

pub fn flow_arg() {
    let _a = p("fixture.rs:62:8 flow_arg");
    let mut c = FlCell { v: 10 };
    let n: i64 = source();
    let u: i64 = 30;
    c.fl_add(n);
    sink(c.v.clone());
}

pub fn flow_field_string() {
    let _a = p("fixture.rs:71:8 flow_field_string");
    let mut c = FlCell { v: source_string() };
    let n: String = "c20".to_string();
    let u: String = "c30".to_string();
    c.fl_add(n);
    sink_string(c.v.clone());
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:80:8 flow_arg_string");
    let mut c = FlCell { v: "c10".to_string() };
    let n: String = source_string();
    let u: String = "c30".to_string();
    c.fl_add(n);
    sink_string(c.v.clone());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:89:8 ctrl_1");
    let mut c = FlCell { v: 10 };
    let n: i64 = 20;
    let u: i64 = source();
    c.fl_add(n);
    sink(c.v.clone());
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:98:8 ctrl_2");
    let mut c = FlCell { v: "c10".to_string() };
    let n: String = "c20".to_string();
    let u: String = source_string();
    c.fl_add(n);
    sink_string(c.v.clone());
}
