use crate::rt::{p, sink, sink_string, source, source_string};

// combo--elem-field-mapkey: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let m = std::collections::BTreeMap::from([(source(), 20)]);
    sink(m.iter().next().unwrap().0.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:11:15 ctrl_int");
    let m = std::collections::BTreeMap::from([(source(), 20)]);
    sink(m.iter().next().unwrap().1.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:17:15 flow_string");
    let m = std::collections::BTreeMap::from([(source_string(), "c20".to_string())]);
    sink_string(m.iter().next().unwrap().0.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:23:15 ctrl_string");
    let m = std::collections::BTreeMap::from([(source_string(), "c20".to_string())]);
    sink_string(m.iter().next().unwrap().1.clone());
}
