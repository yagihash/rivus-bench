use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// decode--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(Dec)] struct CellInt {
    alpha: i64,
    beta: i64,
}

pub(crate) fn flow_int_alpha() {
    let _a = p("fixture.rs:12:15 flow_int_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source());
    m.insert("beta", 20);
    let c = CellInt::from_map(m);
    sink(c.alpha);
}

pub(crate) fn ctrl_int_alpha() {
    let _a = p("fixture.rs:21:15 ctrl_int_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source());
    m.insert("beta", 20);
    let c = CellInt::from_map(m);
    sink(c.beta);
}

pub(crate) fn flow_int_beta() {
    let _a = p("fixture.rs:30:15 flow_int_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source());
    m.insert("alpha", 20);
    let c = CellInt::from_map(m);
    sink(c.beta);
}

pub(crate) fn ctrl_int_beta() {
    let _a = p("fixture.rs:39:15 ctrl_int_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source());
    m.insert("alpha", 20);
    let c = CellInt::from_map(m);
    sink(c.alpha);
}

#[derive(Dec)] struct CellString {
    alpha: String,
    beta: String,
}

pub(crate) fn flow_string_alpha() {
    let _a = p("fixture.rs:53:15 flow_string_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source_string());
    m.insert("beta", "c20".to_string());
    let c = CellString::from_map(m);
    sink_string(c.alpha);
}

pub(crate) fn ctrl_string_alpha() {
    let _a = p("fixture.rs:62:15 ctrl_string_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source_string());
    m.insert("beta", "c20".to_string());
    let c = CellString::from_map(m);
    sink_string(c.beta);
}

pub(crate) fn flow_string_beta() {
    let _a = p("fixture.rs:71:15 flow_string_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source_string());
    m.insert("alpha", "c20".to_string());
    let c = CellString::from_map(m);
    sink_string(c.beta);
}

pub(crate) fn ctrl_string_beta() {
    let _a = p("fixture.rs:80:15 ctrl_string_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source_string());
    m.insert("alpha", "c20".to_string());
    let c = CellString::from_map(m);
    sink_string(c.alpha);
}
