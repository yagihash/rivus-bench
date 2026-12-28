use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-max-fld: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    k: i32,
}

fn max_fld_int(es: &[ItmInt]) -> i64 {
    let _a = p("fixture.rs:10:4 max_fld_int");
    if let Some(e) = es.iter().max_by_key(|e| {
        let _a = p("fixture.rs:12:43 closure");
        e.k
    }) {
        return e.a.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:21:15 flow_int");
    sink(max_fld_int(&[ItmInt { a: 20, k: 1 }, ItmInt { a: source(), k: 3 }, ItmInt { a: 20, k: 2 }]));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:26:15 ctrl_int");
    sink(max_fld_int(&[ItmInt { a: source(), k: 1 }, ItmInt { a: 20, k: 3 }, ItmInt { a: 20, k: 2 }]));
}

struct ItmString {
    a: String,
    k: i32,
}

fn max_fld_string(es: &[ItmString]) -> String {
    let _a = p("fixture.rs:36:4 max_fld_string");
    if let Some(e) = es.iter().max_by_key(|e| {
        let _a = p("fixture.rs:38:43 closure");
        e.k
    }) {
        return e.a.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:47:15 flow_string");
    sink_string(max_fld_string(&[ItmString { a: "c20".to_string(), k: 1 }, ItmString { a: source_string(), k: 3 }, ItmString { a: "c20".to_string(), k: 2 }]));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:52:15 ctrl_string");
    sink_string(max_fld_string(&[ItmString { a: source_string(), k: 1 }, ItmString { a: "c20".to_string(), k: 3 }, ItmString { a: "c20".to_string(), k: 2 }]));
}
