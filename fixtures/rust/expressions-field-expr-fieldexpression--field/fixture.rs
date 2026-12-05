use crate::rt::{d, p, t};

struct Inner {
    y: i32,
}

struct Outer {
    x: i32,
    inner: Inner,
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let mut o = Outer { x: 1, inner: Inner { y: 2 } };
    if d() {
        o.inner.y = 5;
    }
    // A field of a field; reading a field calls nothing.
    let v = o.x + o.inner.y;
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct OvS {
    f: i64,
    g: i64,
}

pub fn flow_read() {
    let _a = p("fixture.rs:34:8 flow_read");
    let mut s = OvS { f: source(), g: 20 };
    s.g = 30;
    sink(s.f ^ s.g);
}

pub fn flow_write() {
    let _a = p("fixture.rs:41:8 flow_write");
    let mut s = OvS { f: 10, g: 20 };
    s.g = source();
    sink(s.f ^ s.g);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:48:8 ctrl_1");
    let mut s = OvS { f: 10, g: source() };
    s.g = 30;
    sink(s.f ^ s.g);
}
