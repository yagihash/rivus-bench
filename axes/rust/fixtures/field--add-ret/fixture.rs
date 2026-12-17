use crate::rt::{p, sink, sink_string, source, source_string};

// field--add-ret: for each type a flow function and its control, which differs from it in one line.

#[derive(Clone)]
struct ItmInt {
    a: i64,
    b: i64,
}

fn add_int(mut es: Vec<ItmInt>, e: ItmInt) -> Vec<ItmInt> {
    let _a = p("fixture.rs:11:4 add_int");
    es.push(e);
    es
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let es = add_int(Vec::new(), ItmInt { a: source(), b: 20 });
    sink(es[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let es = add_int(Vec::new(), ItmInt { a: source(), b: 20 });
    sink(es[0].b.clone());
}

#[derive(Clone)]
struct ItmString {
    a: String,
    b: String,
}

fn add_string(mut es: Vec<ItmString>, e: ItmString) -> Vec<ItmString> {
    let _a = p("fixture.rs:35:4 add_string");
    es.push(e);
    es
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let es = add_string(Vec::new(), ItmString { a: source_string(), b: "c20".to_string() });
    sink_string(es[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:47:15 ctrl_string");
    let es = add_string(Vec::new(), ItmString { a: source_string(), b: "c20".to_string() });
    sink_string(es[0].b.clone());
}
