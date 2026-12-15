use crate::rt::{p, sink, sink_string, source, source_string};

// accessor--macro-rules: for each unit a flow function and its control, which differs from it in one line.

macro_rules! get_v {
    ($c:expr) => {
        $c.v
    };
}

macro_rules! get_w {
    ($c:expr) => {
        $c.w
    };
}

struct CellInt {
    v: i64,
    w: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:22:15 flow_int");
    let c = CellInt { v: source(), w: 20 };
    sink(get_v!(c));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:28:15 ctrl_int");
    let c = CellInt { v: source(), w: 20 };
    sink(get_w!(c));
}

struct CellString {
    v: String,
    w: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(get_v!(c));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:45:15 ctrl_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(get_w!(c));
}
