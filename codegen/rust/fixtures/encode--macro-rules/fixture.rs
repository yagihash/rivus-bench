use crate::rt::{p, sink, sink_string, source, source_string};

macro_rules! to_map {
    ($c:expr) => {{
        let x = $c;
        let mut m = std::collections::BTreeMap::new();
        m.insert("alpha", x.alpha);
        m.insert("beta", x.beta);
        m
    }};
}

// encode--macro-rules: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    alpha: i64,
    beta: i64,
}

pub(crate) fn flow_int_alpha() {
    let _a = p("fixture.rs:20:15 flow_int_alpha");
    let c = CellInt { alpha: source(), beta: 20 };
    let m = to_map!(c);
    let out = m["alpha"].clone();
    sink(out);
}

pub(crate) fn ctrl_int_alpha() {
    let _a = p("fixture.rs:28:15 ctrl_int_alpha");
    let c = CellInt { alpha: source(), beta: 20 };
    let m = to_map!(c);
    let out = m["beta"].clone();
    sink(out);
}

pub(crate) fn flow_int_beta() {
    let _a = p("fixture.rs:36:15 flow_int_beta");
    let c = CellInt { beta: source(), alpha: 20 };
    let m = to_map!(c);
    let out = m["beta"].clone();
    sink(out);
}

pub(crate) fn ctrl_int_beta() {
    let _a = p("fixture.rs:44:15 ctrl_int_beta");
    let c = CellInt { beta: source(), alpha: 20 };
    let m = to_map!(c);
    let out = m["alpha"].clone();
    sink(out);
}

struct CellString {
    alpha: String,
    beta: String,
}

pub(crate) fn flow_string_alpha() {
    let _a = p("fixture.rs:57:15 flow_string_alpha");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    let m = to_map!(c);
    let out = m["alpha"].clone();
    sink_string(out);
}

pub(crate) fn ctrl_string_alpha() {
    let _a = p("fixture.rs:65:15 ctrl_string_alpha");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    let m = to_map!(c);
    let out = m["beta"].clone();
    sink_string(out);
}

pub(crate) fn flow_string_beta() {
    let _a = p("fixture.rs:73:15 flow_string_beta");
    let c = CellString { beta: source_string(), alpha: "c20".to_string() };
    let m = to_map!(c);
    let out = m["beta"].clone();
    sink_string(out);
}

pub(crate) fn ctrl_string_beta() {
    let _a = p("fixture.rs:81:15 ctrl_string_beta");
    let c = CellString { beta: source_string(), alpha: "c20".to_string() };
    let m = to_map!(c);
    let out = m["alpha"].clone();
    sink_string(out);
}
