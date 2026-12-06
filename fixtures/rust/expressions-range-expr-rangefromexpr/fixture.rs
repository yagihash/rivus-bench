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
    // a..: no end.
    let r = (lo() + n)..;
    t(100 + r.start);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_start() {
    let _a = p("fixture.rs:32:8 flow_start");
    let _k = 20;
    let a: i64 = source();
    let r = a..;
    sink(r.start);
}

pub fn flow_start_string() {
    let _a = p("fixture.rs:40:8 flow_start_string");
    let _k = "c20".to_string();
    let a: String = source_string();
    let r = a..;
    sink_string(r.start);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:48:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let r = a..;
    sink(r.start);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:56:8 ctrl_2");
    let _k = source_string();
    let a: String = "c10".to_string();
    let r = a..;
    sink_string(r.start);
}
