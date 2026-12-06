use crate::rt::{p, t};

struct P {
    x: i32,
    y: i32,
}

fn one() -> i32 {
    let _a = p("fixture.rs:8:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:14:4 two");
    t(6);
    2
}

fn base() -> P {
    let _a = p("fixture.rs:20:4 base");
    t(7);
    P { x: 30, y: 40 }
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    // `..base` takes the other fields from another value, evaluated after the fields that are written.
    let s = P {
        x: one(),
        ..base()
    };
    t(100 + s.x * 10 + s.y / 10);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvS<T> {
    f: T,
    g: T,
}

pub fn flow_written() {
    let _a = p("fixture.rs:47:8 flow_written");
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = source();
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn flow_base() {
    let _a = p("fixture.rs:57:8 flow_base");
    let a: i64 = 10;
    let b: i64 = source();
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn flow_written_string() {
    let _a = p("fixture.rs:67:8 flow_written_string");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = source_string();
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}

pub fn flow_base_string() {
    let _a = p("fixture.rs:77:8 flow_base_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let c: String = "c30".to_string();
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:87:8 ctrl_1");
    let a: i64 = source();
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:97:8 ctrl_2");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}
