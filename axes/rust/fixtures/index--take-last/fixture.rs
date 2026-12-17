use crate::rt::{p, sink, sink_string, source, source_string};

// index--take-last: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: source(), b: 20 }];
    sink(xs.last().unwrap().a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: source(), b: 20 }];
    sink(xs.first().unwrap().a.clone());
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: source_string(), b: "c20".to_string() }];
    sink_string(xs.last().unwrap().a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:33:15 ctrl_string");
    let xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: source_string(), b: "c20".to_string() }];
    sink_string(xs.first().unwrap().a.clone());
}
