use crate::rt::{p, sink, sink_string, source, source_string};

// index--take-for: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let xs = vec![ItmInt { a: source(), b: 20 }, ItmInt { a: 30, b: 20 }];
    for e in &xs {
        sink(e.a.clone());
        break;
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: source(), b: 20 }];
    for e in &xs {
        sink(e.a.clone());
        break;
    }
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    for e in &xs {
        sink_string(e.a.clone());
        break;
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:42:15 ctrl_string");
    let xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: source_string(), b: "c20".to_string() }];
    for e in &xs {
        sink_string(e.a.clone());
        break;
    }
}
