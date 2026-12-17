use crate::rt::{p, sink, sink_string, source, source_string};

// index--take-var: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let xs = vec![ItmInt { a: source(), b: 20 }, ItmInt { a: 30, b: 20 }];
    let i = xs.len() - 2;
    sink(xs[i].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let xs = vec![ItmInt { a: source(), b: 20 }, ItmInt { a: 30, b: 20 }];
    let i = xs.len() - 1;
    sink(xs[i].a.clone());
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:29:15 flow_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    let i = xs.len() - 2;
    sink_string(xs[i].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    let i = xs.len() - 1;
    sink_string(xs[i].a.clone());
}
