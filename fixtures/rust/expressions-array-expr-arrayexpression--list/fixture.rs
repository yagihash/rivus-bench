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
    // The elements are evaluated in the order they are written.
    let a = [
        two(),
        one(),
    ];
    t(100 + a[0] * 10 + a[1]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_first() {
    let _a = p("fixture.rs:31:8 flow_first");
    let _k = 30;
    let x = source();
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn flow_second() {
    let _a = p("fixture.rs:43:8 flow_second");
    let _k = 30;
    let x = 10;
    let y = source();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn flow_first_string() {
    let _a = p("fixture.rs:55:8 flow_first_string");
    let _k = "c30".to_string();
    let x = source_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn flow_second_string() {
    let _a = p("fixture.rs:67:8 flow_second_string");
    let _k = "c30".to_string();
    let x = "c10".to_string();
    let y = source_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:79:8 ctrl_1");
    let _k = source();
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:91:8 ctrl_2");
    let _k = source_string();
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}
