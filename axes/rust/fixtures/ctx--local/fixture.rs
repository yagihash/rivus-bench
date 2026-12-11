use crate::rt::{p, sink, sink_string, source, source_string};

// ctx--local: for each type a flow function and its control, which differs from it in one line.

struct RequestInt {
    v: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:9:15 flow_int");
    let a = RequestInt { v: source() };
    let b = RequestInt { v: 20 };
    sink(a.v);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let a = RequestInt { v: source() };
    let b = RequestInt { v: 20 };
    sink(b.v);
}

struct RequestString {
    v: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let a = RequestString { v: source_string() };
    let b = RequestString { v: "c20".to_string() };
    sink_string(a.v);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:34:15 ctrl_string");
    let a = RequestString { v: source_string() };
    let b = RequestString { v: "c20".to_string() };
    sink_string(b.v);
}
