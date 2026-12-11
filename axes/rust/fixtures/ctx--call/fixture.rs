use crate::rt::{p, sink, sink_string, source, source_string};

// ctx--call: for each type a flow function and its control, which differs from it in one line.

struct RequestInt {
    v: i64,
}

fn value_of_int(r: RequestInt) -> i64 {
    let _a = p("fixture.rs:9:4 value_of_int");
    r.v
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let a = RequestInt { v: source() };
    let b = RequestInt { v: 20 };
    let r = value_of_int(a);
    sink(r);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    let a = RequestInt { v: source() };
    let b = RequestInt { v: 20 };
    let r = value_of_int(b);
    sink(r);
}

struct RequestString {
    v: String,
}

fn value_of_string(r: RequestString) -> String {
    let _a = p("fixture.rs:34:4 value_of_string");
    r.v
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let a = RequestString { v: source_string() };
    let b = RequestString { v: "c20".to_string() };
    let r = value_of_string(a);
    sink_string(r);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:47:15 ctrl_string");
    let a = RequestString { v: source_string() };
    let b = RequestString { v: "c20".to_string() };
    let r = value_of_string(b);
    sink_string(r);
}
