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

use crate::rt::{sink, sink_string, source, source_string};

struct OvM<T>(T);

impl<T: Clone> OvM<T> {
    fn add(&self, v: T) -> T {
        let _a = p("fixture.rs:39:8 add");
        if crate::rt::d() { self.0.clone() } else { v }
    }

    fn set(&mut self, v: T) {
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

pub fn flow_arg_string() {
    let _a = p("fixture.rs:60:8 flow_arg_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let _k = "c30".to_string();
    let mut m = OvM(a);
    m.set(b);
    sink_string(m.0);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:70:8 ctrl_1");
    let a: i64 = source();
    let b: i64 = 20;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    sink(m.0);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:80:8 ctrl_2");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let mut m = OvM(a);
    m.set(b);
    sink_string(m.0);
}
