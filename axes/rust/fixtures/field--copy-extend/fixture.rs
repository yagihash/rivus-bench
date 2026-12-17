use crate::rt::{p, sink, sink_string, source, source_string};

// field--copy-extend: for each type a flow function and its control, which differs from it in one line.

#[derive(Clone)]
struct ItmInt {
    a: i64,
    b: i64,
}

fn dup_int(es: &[ItmInt]) -> Vec<ItmInt> {
    let _a = p("fixture.rs:11:4 dup_int");
    let mut out = Vec::new();
    out.extend(es.iter().cloned());
    out
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let es = vec![ItmInt { a: source(), b: 20 }];
    let cp = dup_int(&es);
    sink(cp[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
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
    let _a = p("fixture.rs:38:4 dup_string");
    let mut out = Vec::new();
    out.extend(es.iter().cloned());
    out
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let es = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    let cp = dup_string(&es);
    sink_string(cp[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:52:15 ctrl_string");
    let es = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    let cp = dup_string(&es);
    sink_string(cp[0].b.clone());
}
