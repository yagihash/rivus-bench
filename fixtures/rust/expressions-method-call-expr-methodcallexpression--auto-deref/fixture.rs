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

use crate::rt::{sink, source};

struct OvM(i64);

impl OvM {
    fn add(&self, v: i64) -> i64 {
        let _a = p("fixture.rs:52:8 add");
        self.0 + v
    }

    fn set(&mut self, v: i64) {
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

pub fn ctrl_1() {
    let _a = p("fixture.rs:87:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink(q);
}
