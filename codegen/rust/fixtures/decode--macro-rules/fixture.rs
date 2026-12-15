use crate::rt::{p, sink, sink_string, source, source_string};

// decode--macro-rules: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    alpha: i64,
    beta: i64,
}

macro_rules! from_map_int {
    ($m:expr) => {{
        let x = $m;
        CellInt { alpha: x["alpha"].clone(), beta: x["beta"].clone() }
    }};
}

pub(crate) fn flow_int_alpha() {
    let _a = p("fixture.rs:17:15 flow_int_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source());
    m.insert("beta", 20);
    let c = from_map_int!(m);
    sink(c.alpha);
}

pub(crate) fn ctrl_int_alpha() {
    let _a = p("fixture.rs:26:15 ctrl_int_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source());
    m.insert("beta", 20);
    let c = from_map_int!(m);
    sink(c.beta);
}

pub(crate) fn flow_int_beta() {
    let _a = p("fixture.rs:35:15 flow_int_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source());
    m.insert("alpha", 20);
    let c = from_map_int!(m);
    sink(c.beta);
}

pub(crate) fn ctrl_int_beta() {
    let _a = p("fixture.rs:44:15 ctrl_int_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source());
    m.insert("alpha", 20);
    let c = from_map_int!(m);
    sink(c.alpha);
}

struct CellString {
    alpha: String,
    beta: String,
}

macro_rules! from_map_string {
    ($m:expr) => {{
        let x = $m;
        CellString { alpha: x["alpha"].clone(), beta: x["beta"].clone() }
    }};
}

pub(crate) fn flow_string_alpha() {
    let _a = p("fixture.rs:65:15 flow_string_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source_string());
    m.insert("beta", "c20".to_string());
    let c = from_map_string!(m);
    sink_string(c.alpha);
}

pub(crate) fn ctrl_string_alpha() {
    let _a = p("fixture.rs:74:15 ctrl_string_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source_string());
    m.insert("beta", "c20".to_string());
    let c = from_map_string!(m);
    sink_string(c.beta);
}

pub(crate) fn flow_string_beta() {
    let _a = p("fixture.rs:83:15 flow_string_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source_string());
    m.insert("alpha", "c20".to_string());
    let c = from_map_string!(m);
    sink_string(c.beta);
}

pub(crate) fn ctrl_string_beta() {
    let _a = p("fixture.rs:92:15 ctrl_string_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source_string());
    m.insert("alpha", "c20".to_string());
    let c = from_map_string!(m);
    sink_string(c.alpha);
}
