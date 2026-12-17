use crate::rt::{p, sink, sink_string, source, source_string};

// field--copy-collect: for each type a flow function and its control, which differs from it in one line.

#[derive(Clone)]
struct ItmInt {
    a: i64,
    b: i64,
}

fn dup_int(es: &[ItmInt]) -> Vec<ItmInt> {
    let _a = p("fixture.rs:11:4 dup_int");
    es.iter().cloned().collect()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:16:15 flow_int");
    let es = vec![ItmInt { a: source(), b: 20 }];
    let cp = dup_int(&es);
    sink(cp[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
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
    let _a = p("fixture.rs:36:4 dup_string");
    es.iter().cloned().collect()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let es = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    let cp = dup_string(&es);
    sink_string(cp[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:48:15 ctrl_string");
    let es = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    let cp = dup_string(&es);
    sink_string(cp[0].b.clone());
}
