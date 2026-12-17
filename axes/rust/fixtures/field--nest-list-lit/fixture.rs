use crate::rt::{p, sink, sink_string, source, source_string};

// field--nest-list-lit: for each type a flow function and its control, which differs from it in one line.

struct HoldInt {
    a: i64,
    vs: Vec<i64>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let xs = vec![HoldInt { a: 20, vs: vec![source(), 30] }];
    sink(xs[0].vs[0].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let xs = vec![HoldInt { a: 20, vs: vec![source(), 30] }];
    sink(xs[0].a.clone());
}

struct HoldString {
    a: String,
    vs: Vec<String>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let xs = vec![HoldString { a: "c20".to_string(), vs: vec![source_string(), "c30".to_string()] }];
    sink_string(xs[0].vs[0].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:33:15 ctrl_string");
    let xs = vec![HoldString { a: "c20".to_string(), vs: vec![source_string(), "c30".to_string()] }];
    sink_string(xs[0].a.clone());
}
