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

use crate::rt::{sink, source};

struct OvR(i64);

impl std::ops::Deref for OvR {
    type Target = i64;
    fn deref(&self) -> &i64 {
        let _a = p("fixture.rs:35:8 deref");
        &self.0
    }
}

pub fn flow_read() {
    let _a = p("fixture.rs:41:8 flow_read");
    let a: i64 = source();
    let _k = 20;
    let w = OvR(a);
    let v = *w;
    sink(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:50:8 ctrl_1");
    let a: i64 = 10;
    let _k = source();
    let w = OvR(a);
    let v = *w;
    sink(v);
}
