use crate::rt::{p, sink, sink_string, source, source_string};

// field--nest-lists-fld: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let xs = vec![vec![ItmInt { a: source(), b: 20 }], vec![ItmInt { a: 30, b: 20 }]];
    sink(xs[0][0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let xs = vec![vec![ItmInt { a: source(), b: 20 }], vec![ItmInt { a: 30, b: 20 }]];
    sink(xs[0][0].b.clone());
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let xs = vec![vec![ItmString { a: source_string(), b: "c20".to_string() }], vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }]];
    sink_string(xs[0][0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:33:15 ctrl_string");
    let xs = vec![vec![ItmString { a: source_string(), b: "c20".to_string() }], vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }]];
    sink_string(xs[0][0].b.clone());
}
