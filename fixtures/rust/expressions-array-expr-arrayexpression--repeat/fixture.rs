use crate::rt::{p, t};

fn one() -> i32 {
    let _a = p("fixture.rs:3:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:9:4 two");
    t(6);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    // [x; N] evaluates x once and copies the value N times.
    let a = [two(); 3];
    t(100 + a[0] + a[1] + a[2]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_copy() {
    let _a = p("fixture.rs:28:8 flow_copy");
    let _k = 20;
    let x: i64 = source();
    let a = [&x; 3];
    let r = a[2].clone();
    sink(r);
}

pub fn flow_copy_string() {
    let _a = p("fixture.rs:37:8 flow_copy_string");
    let _k = "c20".to_string();
    let x: String = source_string();
    let a = [&x; 3];
    let r = a[2].clone();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:46:8 ctrl_1");
    let _k = source();
    let x: i64 = 10;
    let a = [&x; 3];
    let r = a[2].clone();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:55:8 ctrl_2");
    let _k = source_string();
    let x: String = "c10".to_string();
    let a = [&x; 3];
    let r = a[2].clone();
    sink_string(r);
}
