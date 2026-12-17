use crate::rt::{p, sink, sink_string, source, source_string};

// combo--elem-alias-call: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

fn at_int(xs: &[ItmInt], i: usize) -> &ItmInt {
    let _a = p("fixture.rs:10:4 at_int");
    &xs[i]
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }];
    xs[0].a = source();
    let p = at_int(&xs, 0);
    sink(p.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }];
    xs[0].a = source();
    let p = at_int(&xs, 1);
    sink(p.a.clone());
}

struct ItmString {
    a: String,
    b: String,
}

fn at_string(xs: &[ItmString], i: usize) -> &ItmString {
    let _a = p("fixture.rs:36:4 at_string");
    &xs[i]
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    xs[0].a = source_string();
    let p = at_string(&xs, 0);
    sink_string(p.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:49:15 ctrl_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    xs[0].a = source_string();
    let p = at_string(&xs, 1);
    sink_string(p.a.clone());
}
