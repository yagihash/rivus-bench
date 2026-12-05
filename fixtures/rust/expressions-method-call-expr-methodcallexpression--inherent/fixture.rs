use crate::rt::{p, t};

struct S {
    v: i32,
}

impl S {
    fn get(&self) -> i32 {
        let _a = p("fixture.rs:8:8 get");
        t(5);
        self.v
    }

    fn bump(&mut self) {
        let _a = p("fixture.rs:14:8 bump");
        t(6);
        self.v += 1;
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    // A method of an inherent impl, called on a value: the receiver is passed as `&S`.
    let s = S { v: 1 };
    let v = s.get();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct OvM(i64);

impl OvM {
    fn add(&self, v: i64) -> i64 {
        let _a = p("fixture.rs:38:8 add");
        self.0 + v
    }

    fn set(&mut self, v: i64) {
        let _a = p("fixture.rs:43:8 set");
        self.0 = v;
    }
}

pub fn flow_receiver() {
    let _a = p("fixture.rs:49:8 flow_receiver");
    let _k = 30;
    let a: i64 = source();
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_arg() {
    let _a = p("fixture.rs:59:8 flow_arg");
    let _k = 30;
    let a: i64 = 10;
    let b: i64 = source();
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:69:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}
