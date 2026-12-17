use crate::rt::{p, sink, sink_string, source, source_string};

// index--move-remove: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: source(), b: 20 }, ItmInt { a: 30, b: 20 }];
    xs.remove(0);
    sink(xs[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: source(), b: 20 }, ItmInt { a: 30, b: 20 }];
    xs.remove(0);
    sink(xs[1].a.clone());
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:29:15 flow_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: source_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    xs.remove(0);
    sink_string(xs[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: source_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    xs.remove(0);
    sink_string(xs[1].a.clone());
}
