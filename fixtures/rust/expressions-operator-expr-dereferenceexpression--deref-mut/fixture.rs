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

use crate::rt::{sink, source};

struct OvR(i64);

impl std::ops::Deref for OvR {
    type Target = i64;
    fn deref(&self) -> &i64 {
        let _a = p("fixture.rs:43:8 deref");
        &self.0
    }
}

impl std::ops::DerefMut for OvR {
    fn deref_mut(&mut self) -> &mut i64 {
        let _a = p("fixture.rs:50:8 deref_mut");
        &mut self.0
    }
}

pub fn flow_read() {
    let _a = p("fixture.rs:56:8 flow_read");
    let a: i64 = source();
    let _k = 30;
    let mut w = OvR(a);
    let seen = *w;
    *w = 20;
    sink(w.0 ^ seen);
}

pub fn flow_write() {
    let _a = p("fixture.rs:66:8 flow_write");
    let a: i64 = 10;
    let _k = 30;
    let mut w = OvR(a);
    let seen = *w;
    *w = source();
    sink(w.0 ^ seen);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:76:8 ctrl_1");
    let a: i64 = 10;
    let _k = source();
    let mut w = OvR(a);
    let seen = *w;
    *w = 20;
    sink(w.0 ^ seen);
}
