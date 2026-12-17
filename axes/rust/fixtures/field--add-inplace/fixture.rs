use crate::rt::{p, sink, sink_string, source, source_string};

// field--add-inplace: for each type a flow function and its control, which differs from it in one line.

#[derive(Clone)]
struct ItmInt {
    a: i64,
    b: i64,
}

fn push_int(es: &mut Vec<ItmInt>, e: ItmInt) {
    let _a = p("fixture.rs:11:4 push_int");
    es.push(e);
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:16:15 flow_int");
    let mut es = Vec::new();
    push_int(&mut es, ItmInt { a: source(), b: 20 });
    sink(es[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let mut es = Vec::new();
    push_int(&mut es, ItmInt { a: source(), b: 20 });
    sink(es[0].b.clone());
}

#[derive(Clone)]
struct ItmString {
    a: String,
    b: String,
}

fn push_string(es: &mut Vec<ItmString>, e: ItmString) {
    let _a = p("fixture.rs:36:4 push_string");
    es.push(e);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let mut es = Vec::new();
    push_string(&mut es, ItmString { a: source_string(), b: "c20".to_string() });
    sink_string(es[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:48:15 ctrl_string");
    let mut es = Vec::new();
    push_string(&mut es, ItmString { a: source_string(), b: "c20".to_string() });
    sink_string(es[0].b.clone());
}
