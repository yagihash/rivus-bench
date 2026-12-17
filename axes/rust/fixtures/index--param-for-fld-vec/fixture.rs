use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-for-fld-vec: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

fn for_vec_int(es: &Vec<ItmInt>) -> i64 {
    let _a = p("fixture.rs:10:4 for_vec_int");
    for e in es {
        return e.a.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let es = vec![ItmInt { a: source(), b: 20 }];
    sink(for_vec_int(&es));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let es = vec![ItmInt { a: 20, b: source() }];
    sink(for_vec_int(&es));
}

struct ItmString {
    a: String,
    b: String,
}

fn for_vec_string(es: &Vec<ItmString>) -> String {
    let _a = p("fixture.rs:35:4 for_vec_string");
    for e in es {
        return e.a.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let es = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    sink_string(for_vec_string(&es));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:49:15 ctrl_string");
    let es = vec![ItmString { a: "c20".to_string(), b: source_string() }];
    sink_string(for_vec_string(&es));
}
