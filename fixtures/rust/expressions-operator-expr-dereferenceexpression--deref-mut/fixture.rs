use crate::rt::{p, t};

// A smart pointer of the fixture: `*w` calls the method of std::ops::DerefMut (and Deref, which it needs) that the fixture implements,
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

impl std::ops::DerefMut for W {
    fn deref_mut(&mut self) -> &mut i32 {
        let _a = p("fixture.rs:19:8 deref_mut");
        t(7);
        &mut self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let mut w = W { v: 6 };
    *w = 7;
    t(100 + w.v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvR<T>(T);

impl<T> std::ops::Deref for OvR<T> {
    type Target = T;
    fn deref(&self) -> &T {
        let _a = p("fixture.rs:43:8 deref");
        &self.0
    }
}

impl<T> std::ops::DerefMut for OvR<T> {
    fn deref_mut(&mut self) -> &mut T {
        let _a = p("fixture.rs:50:8 deref_mut");
        &mut self.0
    }
}

pub fn flow_read() {
    let _a = p("fixture.rs:56:8 flow_read");
    let a: i64 = source();
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_write() {
    let _a = p("fixture.rs:66:8 flow_write");
    let a: i64 = 10;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = source();
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_read_string() {
    let _a = p("fixture.rs:76:8 flow_read_string");
    let a: String = source_string();
    let _k = "c30".to_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_write_string() {
    let _a = p("fixture.rs:86:8 flow_write_string");
    let a: String = "c10".to_string();
    let _k = "c30".to_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = source_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:96:8 ctrl_1");
    let a: i64 = 10;
    let _k = source();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:106:8 ctrl_2");
    let a: String = "c10".to_string();
    let _k = source_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}
