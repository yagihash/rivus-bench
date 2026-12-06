use crate::rt::{p, t};

struct S {
    v: i32,
}

trait Named {
    fn name(&self) -> i32;
}

impl Named for S {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:12:8 name");
        t(5);
        self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:19:8 fixture");
    t(1);
    // A method of a trait that S implements.
    let s = S { v: 1 };
    let v = s.name();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait OvTr<T> {
    fn add(&self, v: T) -> T;
}

struct OvM<T>(T);

impl<T: Clone> OvTr<T> for OvM<T> {
    fn add(&self, v: T) -> T {
        let _a = p("fixture.rs:40:8 add");
        if crate::rt::d() { self.0.clone() } else { v }
    }
}

pub fn flow_receiver() {
    let _a = p("fixture.rs:46:8 flow_receiver");
    let _k = 30;
    let a: i64 = source();
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_arg() {
    let _a = p("fixture.rs:56:8 flow_arg");
    let _k = 30;
    let a: i64 = 10;
    let b: i64 = source();
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_receiver_string() {
    let _a = p("fixture.rs:66:8 flow_receiver_string");
    let _k = "c30".to_string();
    let a: String = source_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:76:8 flow_arg_string");
    let _k = "c30".to_string();
    let a: String = "c10".to_string();
    let b: String = source_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:86:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:96:8 ctrl_2");
    let _k = source_string();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}
