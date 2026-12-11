use crate::rt::{p, sink, sink_string, source, source_string};

// field--nested: for each type a flow function and its control, which differs from it in one line.

struct InnerInt {
    a: i64,
    b: i64,
}

struct OuterInt {
    inner: InnerInt,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let mut o = OuterInt { inner: InnerInt { a: 20, b: 30 } };
    o.inner.a = source();
    sink(o.inner.a);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let mut o = OuterInt { inner: InnerInt { a: 20, b: 30 } };
    o.inner.a = source();
    sink(o.inner.b);
}

struct InnerString {
    a: String,
    b: String,
}

struct OuterString {
    inner: InnerString,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let mut o = OuterString { inner: InnerString { a: "c20".to_string(), b: "c30".to_string() } };
    o.inner.a = source_string();
    sink_string(o.inner.a);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    let mut o = OuterString { inner: InnerString { a: "c20".to_string(), b: "c30".to_string() } };
    o.inner.a = source_string();
    sink_string(o.inner.b);
}
