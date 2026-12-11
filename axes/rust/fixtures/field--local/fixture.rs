use crate::rt::{p, sink, sink_string, source, source_string};

// field--local: for each type a flow function and its control, which differs from it in one line.

struct BoxInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut o = BoxInt { a: 20, b: 30 };
    o.a = source();
    sink(o.a);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let mut o = BoxInt { a: 20, b: 30 };
    o.a = source();
    sink(o.b);
}

struct BoxString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:29:15 flow_string");
    let mut o = BoxString { a: "c20".to_string(), b: "c30".to_string() };
    o.a = source_string();
    sink_string(o.a);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    let mut o = BoxString { a: "c20".to_string(), b: "c30".to_string() };
    o.a = source_string();
    sink_string(o.b);
}
