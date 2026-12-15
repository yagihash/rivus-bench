use crate::rt::{p, sink, sink_string, source, source_string};

// encode--macro-item: for each unit a flow function and its control, which differs from it in one line.

macro_rules! def_to_map {
    ($f:ident, $c:ty, $t:ty) => {
        fn $f(x: $c) -> std::collections::BTreeMap<&'static str, $t> {
            let _a = p("fixture.rs:7:9 to_map");
            let mut m = std::collections::BTreeMap::new();
            m.insert("alpha", x.alpha);
            m.insert("beta", x.beta);
            m
        }
    };
}

struct CellInt {
    alpha: i64,
    beta: i64,
}

def_to_map!(to_map_int, CellInt, i64);

pub(crate) fn flow_int_alpha() {
    let _a = p("fixture.rs:24:15 flow_int_alpha");
    let c = CellInt { alpha: source(), beta: 20 };
    let m = to_map_int(c);
    let out = m["alpha"].clone();
    sink(out);
}

pub(crate) fn ctrl_int_alpha() {
    let _a = p("fixture.rs:32:15 ctrl_int_alpha");
    let c = CellInt { alpha: source(), beta: 20 };
    let m = to_map_int(c);
    let out = m["beta"].clone();
    sink(out);
}

pub(crate) fn flow_int_beta() {
    let _a = p("fixture.rs:40:15 flow_int_beta");
    let c = CellInt { beta: source(), alpha: 20 };
    let m = to_map_int(c);
    let out = m["beta"].clone();
    sink(out);
}

pub(crate) fn ctrl_int_beta() {
    let _a = p("fixture.rs:48:15 ctrl_int_beta");
    let c = CellInt { beta: source(), alpha: 20 };
    let m = to_map_int(c);
    let out = m["alpha"].clone();
    sink(out);
}

struct CellString {
    alpha: String,
    beta: String,
}

def_to_map!(to_map_string, CellString, String);

pub(crate) fn flow_string_alpha() {
    let _a = p("fixture.rs:63:15 flow_string_alpha");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    let m = to_map_string(c);
    let out = m["alpha"].clone();
    sink_string(out);
}

pub(crate) fn ctrl_string_alpha() {
    let _a = p("fixture.rs:71:15 ctrl_string_alpha");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    let m = to_map_string(c);
    let out = m["beta"].clone();
    sink_string(out);
}

pub(crate) fn flow_string_beta() {
    let _a = p("fixture.rs:79:15 flow_string_beta");
    let c = CellString { beta: source_string(), alpha: "c20".to_string() };
    let m = to_map_string(c);
    let out = m["beta"].clone();
    sink_string(out);
}

pub(crate) fn ctrl_string_beta() {
    let _a = p("fixture.rs:87:15 ctrl_string_beta");
    let c = CellString { beta: source_string(), alpha: "c20".to_string() };
    let m = to_map_string(c);
    let out = m["alpha"].clone();
    sink_string(out);
}
