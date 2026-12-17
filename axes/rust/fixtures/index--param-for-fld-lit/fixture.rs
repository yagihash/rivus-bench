use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-for-fld-lit: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

fn for_fld_int(es: &[ItmInt]) -> i64 {
    let _a = p("fixture.rs:10:4 for_fld_int");
    for e in es {
        return e.a.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    sink(for_fld_int(&[ItmInt { a: source(), b: 20 }]));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    sink(for_fld_int(&[ItmInt { a: 20, b: source() }]));
}

struct ItmString {
    a: String,
    b: String,
}

fn for_fld_string(es: &[ItmString]) -> String {
    let _a = p("fixture.rs:33:4 for_fld_string");
    for e in es {
        return e.a.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    sink_string(for_fld_string(&[ItmString { a: source_string(), b: "c20".to_string() }]));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:46:15 ctrl_string");
    sink_string(for_fld_string(&[ItmString { a: "c20".to_string(), b: source_string() }]));
}
