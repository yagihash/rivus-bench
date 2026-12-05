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
    // The receiver is borrowed by the call, as `&mut S` for bump and `&S` for get, with no `&` written.
    let mut s = S { v: 1 };
    s.bump();
    let v = s.get();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct OvM(i64);

impl OvM {
    fn add(&self, v: i64) -> i64 {
        let _a = p("fixture.rs:39:8 add");
        self.0 + v
    }

    fn set(&mut self, v: i64) {
        let _a = p("fixture.rs:44:8 set");
        self.0 = v;
    }
}

pub fn flow_arg() {
    let _a = p("fixture.rs:50:8 flow_arg");
    let a: i64 = 10;
    let b: i64 = source();
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    sink(m.0);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:60:8 ctrl_1");
    let a: i64 = source();
    let b: i64 = 20;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    sink(m.0);
}
