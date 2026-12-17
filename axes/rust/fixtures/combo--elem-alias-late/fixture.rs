use crate::rt::{p, sink, sink_string, source, source_string};

// combo--elem-alias-late: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }];
    xs[0].a = source();
    let p = &xs[0];
    sink(p.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }];
    xs[0].a = source();
    let p = &xs[1];
    sink(p.a.clone());
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    xs[0].a = source_string();
    let p = &xs[0];
    sink_string(p.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:39:15 ctrl_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    xs[0].a = source_string();
    let p = &xs[1];
    sink_string(p.a.clone());
}
