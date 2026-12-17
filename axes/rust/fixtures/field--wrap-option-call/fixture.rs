use crate::rt::{p, sink, sink_string, source, source_string};

// field--wrap-option-call: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

fn get_int(xs: &[ItmInt], i: usize) -> Option<&ItmInt> {
    let _a = p("fixture.rs:10:4 get_int");
    if i < xs.len() {
        Some(&xs[i])
    } else {
        None
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:19:15 flow_int");
    let xs = vec![ItmInt { a: source(), b: 20 }];
    if let Some(e) = get_int(&xs, 0) {
        sink(e.a.clone());
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:27:15 ctrl_int");
    let xs = vec![ItmInt { a: source(), b: 20 }];
    if let Some(e) = get_int(&xs, 0) {
        sink(e.b.clone());
    }
}

struct ItmString {
    a: String,
    b: String,
}

fn get_string(xs: &[ItmString], i: usize) -> Option<&ItmString> {
    let _a = p("fixture.rs:40:4 get_string");
    if i < xs.len() {
        Some(&xs[i])
    } else {
        None
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:49:15 flow_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    if let Some(e) = get_string(&xs, 0) {
        sink_string(e.a.clone());
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:57:15 ctrl_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    if let Some(e) = get_string(&xs, 0) {
        sink_string(e.b.clone());
    }
}
