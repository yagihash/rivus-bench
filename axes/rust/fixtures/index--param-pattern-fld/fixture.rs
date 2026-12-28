use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-pattern-fld: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
}

fn pat_fld_int(es: &[ItmInt]) -> i64 {
    let _a = p("fixture.rs:9:4 pat_fld_int");
    if let [e, ..] = es {
        return e.a.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    sink(pat_fld_int(&[ItmInt { a: source() }, ItmInt { a: 20 }]));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    sink(pat_fld_int(&[ItmInt { a: 20 }, ItmInt { a: source() }]));
}

struct ItmString {
    a: String,
}

fn pat_fld_string(es: &[ItmString]) -> String {
    let _a = p("fixture.rs:31:4 pat_fld_string");
    if let [e, ..] = es {
        return e.a.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    sink_string(pat_fld_string(&[ItmString { a: source_string() }, ItmString { a: "c20".to_string() }]));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    sink_string(pat_fld_string(&[ItmString { a: "c20".to_string() }, ItmString { a: source_string() }]));
}
