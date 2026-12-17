use crate::rt::{p, sink, sink_string, source, source_string};

// field--nest-struct-lit: for each type a flow function and its control, which differs from it in one line.

struct NInInt {
    b: i64,
}

struct NOutInt {
    a: i64,
    inner: NInInt,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let xs = vec![NOutInt { a: source(), inner: NInInt { b: 20 } }];
    sink(xs[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:20:15 ctrl_int");
    let xs = vec![NOutInt { a: source(), inner: NInInt { b: 20 } }];
    sink(xs[0].inner.b.clone());
}

struct NInString {
    b: String,
}

struct NOutString {
    a: String,
    inner: NInString,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:35:15 flow_string");
    let xs = vec![NOutString { a: source_string(), inner: NInString { b: "c20".to_string() } }];
    sink_string(xs[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:41:15 ctrl_string");
    let xs = vec![NOutString { a: source_string(), inner: NInString { b: "c20".to_string() } }];
    sink_string(xs[0].inner.b.clone());
}
