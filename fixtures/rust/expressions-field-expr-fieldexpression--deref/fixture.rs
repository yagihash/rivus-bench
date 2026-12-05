use crate::rt::{d, p, t};
use std::ops::Deref;

struct Inner {
    y: i32,
}

// W derefs to Inner: `w.y` is a field of Inner, reached by calling deref (an implicit call).
struct W {
    inner: Inner,
}

impl Deref for W {
    type Target = Inner;
    fn deref(&self) -> &Inner {
        let _a = p("fixture.rs:15:8 deref");
        t(6);
        &self.inner
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let mut w = W { inner: Inner { y: 2 } };
    if d() {
        w.inner.y = 5;
    }
    let v = w.y;
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct OvS {
    f: i64,
    g: i64,
}

struct OvW(OvS);

impl std::ops::Deref for OvW {
    type Target = OvS;
    fn deref(&self) -> &OvS {
        let _a = p("fixture.rs:47:8 deref");
        &self.0
    }
}

pub fn flow_read() {
    let _a = p("fixture.rs:53:8 flow_read");
    let s = OvS { f: source(), g: 20 };
    let w = OvW(s);
    sink(w.f);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:60:8 ctrl_1");
    let s = OvS { f: 10, g: source() };
    let w = OvW(s);
    sink(w.f);
}
