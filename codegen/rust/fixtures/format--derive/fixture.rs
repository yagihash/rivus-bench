use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// format--derive: for each unit a flow function and its control, which differs from it in one line.

struct InnerInt(i64);

impl std::fmt::Display for InnerInt {
    fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
        let _a = p("fixture.rs:10:8 fmt");
        write!(f, "{}", self.0)
    }
}

#[derive(ShowInt)]
struct CellInt {
    v: InnerInt,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:21:15 flow_int");
    let a = source();
    let b = 20;
    let c = CellInt { v: InnerInt(a) };
    let s = format!("{}", c);
    let out = s[2..].parse::<i64>().unwrap();
    sink(out);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let a = source();
    let b = 20;
    let c = CellInt { v: InnerInt(b) };
    let s = format!("{}", c);
    let out = s[2..].parse::<i64>().unwrap();
    sink(out);
}

struct InnerString(String);

impl std::fmt::Display for InnerString {
    fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
        let _a = p("fixture.rs:44:8 fmt");
        write!(f, "{}", self.0)
    }
}

#[derive(ShowString)]
struct CellString {
    v: InnerString,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:55:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    let c = CellString { v: InnerString(a) };
    let s = format!("{}", c);
    let out = s[2..].parse::<String>().unwrap();
    sink_string(out);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:65:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    let c = CellString { v: InnerString(b) };
    let s = format!("{}", c);
    let out = s[2..].parse::<String>().unwrap();
    sink_string(out);
}
