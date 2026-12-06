use crate::rt::{p, t};

// A smart pointer of the fixture: `*w` calls the method of std::ops::Deref that the fixture implements,
// an implicit call.
struct W {
    v: i32,
}

impl std::ops::Deref for W {
    type Target = i32;
    fn deref(&self) -> &i32 {
        let _a = p("fixture.rs:11:8 deref");
        t(6);
        &self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    let w = W { v: 6 };
    let v = *w;
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvR<T>(T);

impl<T> std::ops::Deref for OvR<T> {
    type Target = T;
    fn deref(&self) -> &T {
        let _a = p("fixture.rs:35:8 deref");
        &self.0
    }
}

pub fn flow_read() {
    let _a = p("fixture.rs:41:8 flow_read");
    let a: i64 = source();
    let _k = 20;
    let w = OvR(a);
    let v = (*w).clone();
    sink(v);
}

pub fn flow_read_string() {
    let _a = p("fixture.rs:50:8 flow_read_string");
    let a: String = source_string();
    let _k = "c20".to_string();
    let w = OvR(a);
    let v = (*w).clone();
    sink_string(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:59:8 ctrl_1");
    let a: i64 = 10;
    let _k = source();
    let w = OvR(a);
    let v = (*w).clone();
    sink(v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:68:8 ctrl_2");
    let a: String = "c10".to_string();
    let _k = source_string();
    let w = OvR(a);
    let v = (*w).clone();
    sink_string(v);
}
