use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-pop-fld: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
}

fn pop_fld_int(mut es: Vec<ItmInt>) -> i64 {
    let _a = p("fixture.rs:9:4 pop_fld_int");
    if let Some(e) = es.pop() {
        return e.a.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    sink(pop_fld_int(vec![ItmInt { a: 20 }, ItmInt { a: source() }]));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    sink(pop_fld_int(vec![ItmInt { a: source() }, ItmInt { a: 20 }]));
}

struct ItmString {
    a: String,
}

fn pop_fld_string(mut es: Vec<ItmString>) -> String {
    let _a = p("fixture.rs:31:4 pop_fld_string");
    if let Some(e) = es.pop() {
        return e.a.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    sink_string(pop_fld_string(vec![ItmString { a: "c20".to_string() }, ItmString { a: source_string() }]));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    sink_string(pop_fld_string(vec![ItmString { a: source_string() }, ItmString { a: "c20".to_string() }]));
}
