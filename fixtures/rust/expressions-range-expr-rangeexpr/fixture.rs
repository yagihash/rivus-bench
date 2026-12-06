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
    // a..b: both operands are evaluated, the start first; the end is not in the range.
    let r = (lo() + n)
        ..hi();
    t(100 + r.start * 10 + r.end);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_start() {
    let _a = p("fixture.rs:33:8 flow_start");
    let _k = 30;
    let a: i64 = source();
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_end() {
    let _a = p("fixture.rs:42:8 flow_end");
    let _k = 30;
    let a: i64 = 10;
    let b: i64 = source();
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_start_string() {
    let _a = p("fixture.rs:51:8 flow_start_string");
    let _k = "c30".to_string();
    let a: String = source_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_end_string() {
    let _a = p("fixture.rs:60:8 flow_end_string");
    let _k = "c30".to_string();
    let a: String = "c10".to_string();
    let b: String = source_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:69:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:78:8 ctrl_2");
    let _k = source_string();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}
