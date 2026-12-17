use crate::rt::{p, sink, sink_string, source, source_string};

// field--nest-list-call: for each type a flow function and its control, which differs from it in one line.

struct HoldInt {
    a: i64,
    vs: Vec<i64>,
}

fn rd_int(h: &HoldInt) -> i64 {
    let _a = p("fixture.rs:10:4 rd_int");
    h.vs[0].clone()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let xs = vec![HoldInt { a: 20, vs: vec![source(), 30] }];
    sink(rd_int(&xs[0]));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let xs = vec![HoldInt { a: source(), vs: vec![20, 30] }];
    sink(rd_int(&xs[0]));
}

struct HoldString {
    a: String,
    vs: Vec<String>,
}

fn rd_string(h: &HoldString) -> String {
    let _a = p("fixture.rs:32:4 rd_string");
    h.vs[0].clone()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let xs = vec![HoldString { a: "c20".to_string(), vs: vec![source_string(), "c30".to_string()] }];
    sink_string(rd_string(&xs[0]));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:43:15 ctrl_string");
    let xs = vec![HoldString { a: source_string(), vs: vec!["c20".to_string(), "c30".to_string()] }];
    sink_string(rd_string(&xs[0]));
}
