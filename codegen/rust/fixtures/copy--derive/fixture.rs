use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// copy--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(DupInt)]
struct CellInt {
    v: i64,
    w: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:13:15 flow_int");
    let c = CellInt { v: source(), w: 20 };
    let d = c.dup();
    sink(d.v);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:20:15 ctrl_int");
    let c = CellInt { v: source(), w: 20 };
    let d = c.dup();
    sink(d.w);
}

#[derive(DupString)]
struct CellString {
    v: String,
    w: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    let d = c.dup();
    sink_string(d.v);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:40:15 ctrl_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    let d = c.dup();
    sink_string(d.w);
}
