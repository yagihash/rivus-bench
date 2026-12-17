use crate::rt::{p, sink, sink_string, source, source_string};

// field--nest-struct-set: for each type a flow function and its control, which differs from it in one line.

struct NInInt {
    b: i64,
}

struct NOutInt {
    a: i64,
    inner: NInInt,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let mut xs = vec![NOutInt { a: 30, inner: NInInt { b: 30 } }];
    xs[0].inner.b = source();
    xs[0].a = 20;
    sink(xs[0].inner.b.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    let mut xs = vec![NOutInt { a: 30, inner: NInInt { b: 30 } }];
    xs[0].inner.b = source();
    xs[0].a = 20;
    sink(xs[0].a.clone());
}

struct NInString {
    b: String,
}

struct NOutString {
    a: String,
    inner: NInString,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let mut xs = vec![NOutString { a: "c30".to_string(), inner: NInString { b: "c30".to_string() } }];
    xs[0].inner.b = source_string();
    xs[0].a = "c20".to_string();
    sink_string(xs[0].inner.b.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:47:15 ctrl_string");
    let mut xs = vec![NOutString { a: "c30".to_string(), inner: NInString { b: "c30".to_string() } }];
    xs[0].inner.b = source_string();
    xs[0].a = "c20".to_string();
    sink_string(xs[0].a.clone());
}
