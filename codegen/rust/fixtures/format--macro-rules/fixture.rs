use crate::rt::{p, sink, sink_string, source, source_string};

// format--macro-rules: for each unit a flow function and its control, which differs from it in one line.

macro_rules! show {
    ($c:expr) => {
        format!("v={}", $c.v)
    };
}

struct CellInt {
    v: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let a = source();
    let c = CellInt { v: a };
    let s = show!(c);
    let out = s[2..].parse::<i64>().unwrap();
    sink(out);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let a = source();
    let c = CellInt { v: 20 };
    let s = show!(c);
    let out = s[2..].parse::<i64>().unwrap();
    sink(out);
}

struct CellString {
    v: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let a = source_string();
    let c = CellString { v: a };
    let s = show!(c);
    let out = s[2..].parse::<String>().unwrap();
    sink_string(out);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:46:15 ctrl_string");
    let a = source_string();
    let c = CellString { v: "c20".to_string() };
    let s = show!(c);
    let out = s[2..].parse::<String>().unwrap();
    sink_string(out);
}
