use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// accessor--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(GetInt)]
struct CellInt {
    v: i64,
    w: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:13:15 flow_int");
    let c = CellInt { v: source(), w: 20 };
    sink(c.get_v());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let c = CellInt { v: source(), w: 20 };
    sink(c.get_w());
}

#[derive(GetString)]
struct CellString {
    v: String,
    w: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(c.get_v());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:37:15 ctrl_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(c.get_w());
}
