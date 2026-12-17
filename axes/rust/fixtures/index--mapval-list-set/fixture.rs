use crate::rt::{p, sink, sink_string, source, source_string};

// index--mapval-list-set: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", vec![30, 30]);
    m.get_mut("k").unwrap()[0] = source();
    m.get_mut("k").unwrap()[1] = 20;
    sink(m["k"][0].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:14:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", vec![30, 30]);
    m.get_mut("k").unwrap()[0] = source();
    m.get_mut("k").unwrap()[1] = 20;
    sink(m["k"][1].clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:23:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", vec!["c30".to_string(), "c30".to_string()]);
    m.get_mut("k").unwrap()[0] = source_string();
    m.get_mut("k").unwrap()[1] = "c20".to_string();
    sink_string(m["k"][0].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:32:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", vec!["c30".to_string(), "c30".to_string()]);
    m.get_mut("k").unwrap()[0] = source_string();
    m.get_mut("k").unwrap()[1] = "c20".to_string();
    sink_string(m["k"][1].clone());
}
