use crate::rt::{p, t};
use std::ops::Deref;

struct S {
    v: i32,
}

impl S {
    fn get(&self) -> i32 {
        let _a = p("fixture.rs:9:8 get");
        t(5);
        self.v
    }

    fn bump(&mut self) {
        let _a = p("fixture.rs:15:8 bump");
        t(6);
        self.v += 1;
    }
}

// W derefs to S: `w.get()` calls deref (an implicit call), then get on the S it returns.
struct W {
    s: S,
}

impl Deref for W {
    type Target = S;
    fn deref(&self) -> &S {
        let _a = p("fixture.rs:29:8 deref");
        t(7);
        &self.s
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:36:8 fixture");
    t(1);
    let w = W { s: S { v: 1 } };
    let v = w.get();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvM<T>(T);

impl<T: Clone> OvM<T> {
    fn add(&self, v: T) -> T {
        let _a = p("fixture.rs:52:8 add");
        if crate::rt::d() { self.0.clone() } else { v }
    }

    fn set(&mut self, v: T) {
        let _a = p("fixture.rs:57:8 set");
        self.0 = v;
    }
}

pub fn flow_receiver() {
    let _a = p("fixture.rs:63:8 flow_receiver");
    let _k = 30;
    let a: i64 = source();
    let b: i64 = 20;
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink(q);
}

pub fn flow_arg() {
    let _a = p("fixture.rs:75:8 flow_arg");
    let _k = 30;
    let a: i64 = 10;
    let b: i64 = source();
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink(q);
}

pub fn flow_receiver_string() {
    let _a = p("fixture.rs:87:8 flow_receiver_string");
    let _k = "c30".to_string();
    let a: String = source_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink_string(q);
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:99:8 flow_arg_string");
    let _k = "c30".to_string();
    let a: String = "c10".to_string();
    let b: String = source_string();
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink_string(q);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:111:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink(q);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:123:8 ctrl_2");
    let _k = source_string();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink_string(q);
}
