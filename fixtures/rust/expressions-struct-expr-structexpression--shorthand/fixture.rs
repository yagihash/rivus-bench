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
    // `P { x, y }` is `P { x: x, y: y }`.
    let x = one();
    let y = two();
    let s = P { x, y };
    t(100 + s.x * 10 + s.y / 10);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvS<T> {
    f: T,
    g: T,
}

pub fn flow_f() {
    let _a = p("fixture.rs:46:8 flow_f");
    let _k = 30;
    let f: i64 = source();
    let g: i64 = 20;
    let s = OvS { f, g };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn flow_g() {
    let _a = p("fixture.rs:55:8 flow_g");
    let _k = 30;
    let f: i64 = 10;
    let g: i64 = source();
    let s = OvS { f, g };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn flow_f_string() {
    let _a = p("fixture.rs:64:8 flow_f_string");
    let _k = "c30".to_string();
    let f: String = source_string();
    let g: String = "c20".to_string();
    let s = OvS { f, g };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}

pub fn flow_g_string() {
    let _a = p("fixture.rs:73:8 flow_g_string");
    let _k = "c30".to_string();
    let f: String = "c10".to_string();
    let g: String = source_string();
    let s = OvS { f, g };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:82:8 ctrl_1");
    let _k = source();
    let f: i64 = 10;
    let g: i64 = 20;
    let s = OvS { f, g };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:91:8 ctrl_2");
    let _k = source_string();
    let f: String = "c10".to_string();
    let g: String = "c20".to_string();
    let s = OvS { f, g };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}
