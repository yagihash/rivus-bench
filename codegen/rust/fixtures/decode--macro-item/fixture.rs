use crate::rt::{p, sink, sink_string, source, source_string};

macro_rules! def_from_map {
    ($f:ident, $c:ident, $t:ty) => {
        fn $f(x: std::collections::BTreeMap<&'static str, $t>) -> $c {
            let _a = p("fixture.rs:5:9 from_map");
            $c { alpha: x["alpha"].clone(), beta: x["beta"].clone() }
        }
    };
}

// decode--macro-item: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    alpha: i64,
    beta: i64,
}

def_from_map!(from_map_int, CellInt, i64);

pub(crate) fn flow_int_alpha() {
    let _a = p("fixture.rs:21:15 flow_int_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source());
    m.insert("beta", 20);
    let c = from_map_int(m);
    sink(c.alpha);
}

pub(crate) fn ctrl_int_alpha() {
    let _a = p("fixture.rs:30:15 ctrl_int_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source());
    m.insert("beta", 20);
    let c = from_map_int(m);
    sink(c.beta);
}

pub(crate) fn flow_int_beta() {
    let _a = p("fixture.rs:39:15 flow_int_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source());
    m.insert("alpha", 20);
    let c = from_map_int(m);
    sink(c.beta);
}

pub(crate) fn ctrl_int_beta() {
    let _a = p("fixture.rs:48:15 ctrl_int_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source());
    m.insert("alpha", 20);
    let c = from_map_int(m);
    sink(c.alpha);
}

struct CellString {
    alpha: String,
    beta: String,
}

def_from_map!(from_map_string, CellString, String);

pub(crate) fn flow_string_alpha() {
    let _a = p("fixture.rs:64:15 flow_string_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source_string());
    m.insert("beta", "c20".to_string());
    let c = from_map_string(m);
    sink_string(c.alpha);
}

pub(crate) fn ctrl_string_alpha() {
    let _a = p("fixture.rs:73:15 ctrl_string_alpha");
    let mut m = std::collections::BTreeMap::new();
    m.insert("alpha", source_string());
    m.insert("beta", "c20".to_string());
    let c = from_map_string(m);
    sink_string(c.beta);
}

pub(crate) fn flow_string_beta() {
    let _a = p("fixture.rs:82:15 flow_string_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source_string());
    m.insert("alpha", "c20".to_string());
    let c = from_map_string(m);
    sink_string(c.beta);
}

pub(crate) fn ctrl_string_beta() {
    let _a = p("fixture.rs:91:15 ctrl_string_beta");
    let mut m = std::collections::BTreeMap::new();
    m.insert("beta", source_string());
    m.insert("alpha", "c20".to_string());
    let c = from_map_string(m);
    sink_string(c.alpha);
}
