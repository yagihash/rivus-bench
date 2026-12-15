use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// encode--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(EncInt)]
struct CellInt {
    alpha: i64,
    beta: i64,
}

pub(crate) fn flow_int_alpha() {
    let _a = p("fixture.rs:13:15 flow_int_alpha");
    let c = CellInt { alpha: source(), beta: 20 };
    let m = c.to_map();
    let out = m["alpha"].clone();
    sink(out);
}

pub(crate) fn ctrl_int_alpha() {
    let _a = p("fixture.rs:21:15 ctrl_int_alpha");
    let c = CellInt { alpha: source(), beta: 20 };
    let m = c.to_map();
    let out = m["beta"].clone();
    sink(out);
}

pub(crate) fn flow_int_beta() {
    let _a = p("fixture.rs:29:15 flow_int_beta");
    let c = CellInt { beta: source(), alpha: 20 };
    let m = c.to_map();
    let out = m["beta"].clone();
    sink(out);
}

pub(crate) fn ctrl_int_beta() {
    let _a = p("fixture.rs:37:15 ctrl_int_beta");
    let c = CellInt { beta: source(), alpha: 20 };
    let m = c.to_map();
    let out = m["alpha"].clone();
    sink(out);
}

#[derive(EncString)]
struct CellString {
    alpha: String,
    beta: String,
}

pub(crate) fn flow_string_alpha() {
    let _a = p("fixture.rs:51:15 flow_string_alpha");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    let m = c.to_map();
    let out = m["alpha"].clone();
    sink_string(out);
}

pub(crate) fn ctrl_string_alpha() {
    let _a = p("fixture.rs:59:15 ctrl_string_alpha");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    let m = c.to_map();
    let out = m["beta"].clone();
    sink_string(out);
}

pub(crate) fn flow_string_beta() {
    let _a = p("fixture.rs:67:15 flow_string_beta");
    let c = CellString { beta: source_string(), alpha: "c20".to_string() };
    let m = c.to_map();
    let out = m["beta"].clone();
    sink_string(out);
}

pub(crate) fn ctrl_string_beta() {
    let _a = p("fixture.rs:75:15 ctrl_string_beta");
    let c = CellString { beta: source_string(), alpha: "c20".to_string() };
    let m = c.to_map();
    let out = m["alpha"].clone();
    sink_string(out);
}
