use crate::rt::{d, p, t};

fn lo() -> i32 {
    let _a = p("fixture.rs:3:4 lo");
    t(5);
    1
}

fn hi() -> i32 {
    let _a = p("fixture.rs:9:4 hi");
    t(6);
    3
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    // a..=b: the end is in the range.
    let r = (lo() + n)
        ..=hi();
    let s = *r.start();
    let e = *r.end();
    t(100 + s * 10 + e);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_start() {
    let _a = p("fixture.rs:35:8 flow_start");
    let _k = 30;
    let a: i64 = source();
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    sink(if crate::rt::d() { s2 } else { e2 });
}

pub fn flow_end() {
    let _a = p("fixture.rs:48:8 flow_end");
    let _k = 30;
    let a: i64 = 10;
    let b: i64 = source();
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    sink(if crate::rt::d() { s2 } else { e2 });
}

pub fn flow_start_string() {
    let _a = p("fixture.rs:61:8 flow_start_string");
    let _k = "c30".to_string();
    let a: String = source_string();
    let b: String = "c20".to_string();
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    sink_string(if crate::rt::d() { s2 } else { e2 });
}

pub fn flow_end_string() {
    let _a = p("fixture.rs:74:8 flow_end_string");
    let _k = "c30".to_string();
    let a: String = "c10".to_string();
    let b: String = source_string();
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    sink_string(if crate::rt::d() { s2 } else { e2 });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:87:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    sink(if crate::rt::d() { s2 } else { e2 });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:100:8 ctrl_2");
    let _k = source_string();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    sink_string(if crate::rt::d() { s2 } else { e2 });
}
