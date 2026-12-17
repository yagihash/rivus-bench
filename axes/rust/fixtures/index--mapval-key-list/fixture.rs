use crate::rt::{p, sink, sink_string, source, source_string};

// index--mapval-key-list: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", vec![source()]);
    m.insert("k", vec![20]);
    sink(m["j"][0].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:13:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", vec![source()]);
    m.insert("k", vec![20]);
    sink(m["k"][0].clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:21:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", vec![source_string()]);
    m.insert("k", vec!["c20".to_string()]);
    sink_string(m["j"][0].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:29:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", vec![source_string()]);
    m.insert("k", vec!["c20".to_string()]);
    sink_string(m["k"][0].clone());
}
