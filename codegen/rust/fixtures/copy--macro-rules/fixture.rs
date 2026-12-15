use crate::rt::{p, sink, sink_string, source, source_string};

// copy--macro-rules: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    v: i64,
    w: i64,
}

macro_rules! dup_int {
    ($c:expr) => {{
        let x = $c;
        CellInt { v: x.v.clone(), w: x.w.clone() }
    }};
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let c = CellInt { v: source(), w: 20 };
    let d = dup_int!(c);
    sink(d.v);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let c = CellInt { v: source(), w: 20 };
    let d = dup_int!(c);
    sink(d.w);
}

struct CellString {
    v: String,
    w: String,
}

macro_rules! dup_string {
    ($c:expr) => {{
        let x = $c;
        CellString { v: x.v.clone(), w: x.w.clone() }
    }};
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    let d = dup_string!(c);
    sink_string(d.v);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:50:15 ctrl_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    let d = dup_string!(c);
    sink_string(d.w);
}
