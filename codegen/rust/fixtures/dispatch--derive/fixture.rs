use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// dispatch--derive: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    alpha: i64,
    beta: i64,
}

fn alpha_int(c: CellInt) -> i64 {
    let _a = p("fixture.rs:12:4 alpha_int");
    c.alpha
}

fn beta_int(c: CellInt) -> i64 {
    let _a = p("fixture.rs:17:4 beta_int");
    c.beta
}

#[derive(DispatchInt)]
struct PickInt(CellInt);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let c = CellInt { alpha: source(), beta: 20 };
    sink(PickInt(c).get("alpha"));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let c = CellInt { alpha: source(), beta: 20 };
    sink(PickInt(c).get("beta"));
}

struct CellString {
    alpha: String,
    beta: String,
}

fn alpha_string(c: CellString) -> String {
    let _a = p("fixture.rs:42:4 alpha_string");
    c.alpha
}

fn beta_string(c: CellString) -> String {
    let _a = p("fixture.rs:47:4 beta_string");
    c.beta
}

#[derive(DispatchString)]
struct PickString(CellString);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:55:15 flow_string");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    sink_string(PickString(c).get("alpha"));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:61:15 ctrl_string");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    sink_string(PickString(c).get("beta"));
}
