use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// passthru--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(ThruInt)]
struct WrapInt(i64);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let a = source();
    let b = 20;
    sink(WrapInt(a).thru());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let a = source();
    let b = 20;
    sink(WrapInt(b).thru());
}

#[derive(ThruString)]
struct WrapString(String);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(WrapString(a).thru());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:34:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(WrapString(b).thru());
}
