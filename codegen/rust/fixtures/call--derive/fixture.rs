use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// call--derive: for each unit a flow function and its control, which differs from it in one line.

fn new_int(v: i64) -> WrapInt {
    let _a = p("fixture.rs:7:4 new_int");
    WrapInt(v)
}

#[derive(CallInt)]
struct WrapInt(i64);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let a = source();
    let b = 20;
    let w = WrapInt::from(a);
    sink(w.0);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let a = source();
    let b = 20;
    let w = WrapInt::from(b);
    sink(w.0);
}

fn new_string(v: String) -> WrapString {
    let _a = p("fixture.rs:31:4 new_string");
    WrapString(v)
}

#[derive(CallString)]
struct WrapString(String);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    let w = WrapString::from(a);
    sink_string(w.0);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:47:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    let w = WrapString::from(b);
    sink_string(w.0);
}
