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

use crate::rt::{sink, sink_string, source, source_string};

struct OvS<T> {
    f: T,
    g: T,
}

pub fn flow_read() {
    let _a = p("fixture.rs:34:8 flow_read");
    let a = source();
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn flow_write() {
    let _a = p("fixture.rs:46:8 flow_write");
    let a = 10;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = source();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn flow_read_string() {
    let _a = p("fixture.rs:58:8 flow_read_string");
    let a = source_string();
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn flow_write_string() {
    let _a = p("fixture.rs:70:8 flow_write_string");
    let a = "c10".to_string();
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = source_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:82:8 ctrl_1");
    let a = 10;
    let b = source();
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:94:8 ctrl_2");
    let a = "c10".to_string();
    let b = source_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}
