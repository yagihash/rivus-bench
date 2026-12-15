use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// call--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(Call)]
struct WrapInt(i64);

impl WrapInt {
    fn make(v: i64) -> WrapInt {
        let _a = p("fixture.rs:11:8 make");
        WrapInt(v)
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let a = source();
    let w = WrapInt::from(a);
    sink(w.0);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let a = source();
    let w = WrapInt::from(20);
    sink(w.0);
}

#[derive(Call)]
struct WrapString(String);

impl WrapString {
    fn make(v: String) -> WrapString {
        let _a = p("fixture.rs:35:8 make");
        WrapString(v)
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let a = source_string();
    let w = WrapString::from(a);
    sink_string(w.0);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:48:15 ctrl_string");
    let a = source_string();
    let w = WrapString::from("c20".to_string());
    sink_string(w.0);
}
