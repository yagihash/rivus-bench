use crate::rt::{d, p, t};

// `=` stores the value of the right operand, which is evaluated first, in the place of the left one.
fn value() -> i32 {
    let _a = p("fixture.rs:4:4 value");
    t(5);
    7
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut x = 6;
    if d() {
        x = 8;
    }
    t(x);
    x =
        value();
    t(100 + x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_assign() {
    let _a = p("fixture.rs:28:8 flow_assign");
    let mut x: i64 = 10;
    let w = x;
    x = source();
    sink(x);
}

pub fn flow_assign_string() {
    let _a = p("fixture.rs:36:8 flow_assign_string");
    let mut x: String = "c10".to_string();
    let w = x;
    x = source_string();
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:44:8 ctrl_1");
    let mut x: i64 = source();
    let w = x;
    x = 20;
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:52:8 ctrl_2");
    let mut x: String = source_string();
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}
