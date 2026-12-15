use crate::rt::{p, sink, sink_string, source, source_string};

macro_rules! show {
    ($c:expr) => {
        format!("v={}", $c.v)
    };
}

// format--macro-rules: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    v: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let a = source();
    let b = 20;
    let c = CellInt { v: a };
    let s = show!(c);
    let out = s[2..].parse::<i64>().unwrap();
    sink(out);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let a = source();
    let b = 20;
    let c = CellInt { v: b };
    let s = show!(c);
    let out = s[2..].parse::<i64>().unwrap();
    sink(out);
}

struct CellString {
    v: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    let c = CellString { v: a };
    let s = show!(c);
    let out = s[2..].parse::<String>().unwrap();
    sink_string(out);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:49:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    let c = CellString { v: b };
    let s = show!(c);
    let out = s[2..].parse::<String>().unwrap();
    sink_string(out);
}
