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

use crate::rt::{sink, source};

trait OvTr {
    fn add(&self, v: i64) -> i64;
}

struct OvM(i64);

impl OvTr for OvM {
    fn add(&self, v: i64) -> i64 {
        let _a = p("fixture.rs:40:8 add");
        self.0 + v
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

pub fn ctrl_1() {
    let _a = p("fixture.rs:66:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}
