use crate::rt::{p, sink, sink_string, source, source_string};

// field--nest-struct-for: for each type a flow function and its control, which differs from it in one line.

struct NInInt {
    b: i64,
}

struct NOutInt {
    a: i64,
    inner: NInInt,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let xs = vec![NOutInt { a: 20, inner: NInInt { b: source() } }];
    for e in &xs {
        sink(e.inner.b.clone());
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    let xs = vec![NOutInt { a: 20, inner: NInInt { b: source() } }];
    for e in &xs {
        sink(e.a.clone());
    }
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
    let xs = vec![NOutString { a: "c20".to_string(), inner: NInString { b: source_string() } }];
    for e in &xs {
        sink_string(e.inner.b.clone());
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:47:15 ctrl_string");
    let xs = vec![NOutString { a: "c20".to_string(), inner: NInString { b: source_string() } }];
    for e in &xs {
        sink_string(e.a.clone());
    }
}
