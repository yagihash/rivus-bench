use crate::rt::{p, sink, sink_string, source, source_string};

// index--mapval-list: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", vec![source(), 20]);
    sink(m["k"][0].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:12:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", vec![source(), 20]);
    sink(m["k"][1].clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:19:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", vec![source_string(), "c20".to_string()]);
    sink_string(m["k"][0].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:26:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", vec![source_string(), "c20".to_string()]);
    sink_string(m["k"][1].clone());
}
