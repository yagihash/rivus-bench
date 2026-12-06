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

use crate::rt::{sink, sink_string, source, source_string};

struct OvS<T> {
    f: T,
    g: T,
}

struct OvW<T>(OvS<T>);

impl<T> std::ops::Deref for OvW<T> {
    type Target = OvS<T>;
    fn deref(&self) -> &OvS<T> {
        let _a = p("fixture.rs:47:8 deref");
        &self.0
    }
}

pub fn flow_read() {
    let _a = p("fixture.rs:53:8 flow_read");
    let a = source();
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn flow_read_string() {
    let _a = p("fixture.rs:63:8 flow_read_string");
    let a = source_string();
    let b = "c20".to_string();
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:73:8 ctrl_1");
    let a = 10;
    let b = source();
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:83:8 ctrl_2");
    let a = "c10".to_string();
    let b = source_string();
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink_string(r);
}
