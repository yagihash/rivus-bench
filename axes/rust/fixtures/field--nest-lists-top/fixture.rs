use crate::rt::{p, sink, sink_string, source, source_string};

// field--nest-lists-top: for each type a flow function and its control, which differs from it in one line.

struct GridInt {
    n: i64,
    rows: Vec<Vec<i64>>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let g = GridInt { n: 20, rows: vec![vec![source(), 30]] };
    sink(g.rows[0][0].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let g = GridInt { n: 20, rows: vec![vec![source(), 30]] };
    sink(g.n.clone());
}

struct GridString {
    n: String,
    rows: Vec<Vec<String>>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let g = GridString { n: "c20".to_string(), rows: vec![vec![source_string(), "c30".to_string()]] };
    sink_string(g.rows[0][0].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:33:15 ctrl_string");
    let g = GridString { n: "c20".to_string(), rows: vec![vec![source_string(), "c30".to_string()]] };
    sink_string(g.n.clone());
}
