use crate::rt::{p, sink, sink_string, source, source_string};

// field--copy-loop: for each type a flow function and its control, which differs from it in one line.

#[derive(Clone)]
struct ItmInt {
    a: i64,
    b: i64,
}

fn dup_int(es: &[ItmInt]) -> Vec<ItmInt> {
    let _a = p("fixture.rs:11:4 dup_int");
    let mut out = Vec::new();
    for e in es {
        out.push(e.clone());
    }
    out
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:20:15 flow_int");
    let es = vec![ItmInt { a: source(), b: 20 }];
    let cp = dup_int(&es);
    sink(cp[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:27:15 ctrl_int");
    let es = vec![ItmInt { a: source(), b: 20 }];
    let cp = dup_int(&es);
    sink(cp[0].b.clone());
}

#[derive(Clone)]
struct ItmString {
    a: String,
    b: String,
}

fn dup_string(es: &[ItmString]) -> Vec<ItmString> {
    let _a = p("fixture.rs:40:4 dup_string");
    let mut out = Vec::new();
    for e in es {
        out.push(e.clone());
    }
    out
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:49:15 flow_string");
    let es = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    let cp = dup_string(&es);
    sink_string(cp[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:56:15 ctrl_string");
    let es = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    let cp = dup_string(&es);
    sink_string(cp[0].b.clone());
}
