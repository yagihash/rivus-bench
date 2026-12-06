use crate::rt::{p, t};

// A borrow takes the address of a place and calls nothing, so the fixture only has the borrow, bound to a variable.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let x = 1;
    let _r = &raw const x;
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_read() {
    let _a = p("fixture.rs:16:8 flow_read");
    let x: i64 = source();
    let _k = 20;
    let p = &raw const x;
    let v = unsafe { (*p).clone() };
    sink(v);
}

pub fn flow_read_string() {
    let _a = p("fixture.rs:25:8 flow_read_string");
    let x: String = source_string();
    let _k = "c20".to_string();
    let p = &raw const x;
    let v = unsafe { (*p).clone() };
    sink_string(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:34:8 ctrl_1");
    let x: i64 = 10;
    let _k = source();
    let p = &raw const x;
    let v = unsafe { (*p).clone() };
    sink(v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:43:8 ctrl_2");
    let x: String = "c10".to_string();
    let _k = source_string();
    let p = &raw const x;
    let v = unsafe { (*p).clone() };
    sink_string(v);
}
