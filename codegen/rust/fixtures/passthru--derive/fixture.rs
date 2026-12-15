use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// passthru--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(Thru)]
struct WrapInt(i64);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let a = source();
    sink(WrapInt(a).thru());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let a = source();
    sink(WrapInt(20).thru());
}

#[derive(Thru)]
struct WrapString(String);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:25:15 flow_string");
    let a = source_string();
    sink_string(WrapString(a).thru());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:31:15 ctrl_string");
    let a = source_string();
    sink_string(WrapString("c20".to_string()).thru());
}
