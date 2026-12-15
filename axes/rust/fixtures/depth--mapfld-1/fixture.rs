use crate::rt::{p, sink, sink_string, source, source_string};

// depth--mapfld-1: for each type a flow function and its control, which differs from it in one line.

struct Lv1Int {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", Lv1Int { a: 20, b: 30 });
    m.get_mut("k").unwrap().a = source();
    sink(m["k"].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", Lv1Int { a: 20, b: 30 });
    m.get_mut("k").unwrap().a = source();
    sink(m["k"].b.clone());
}

struct Lv1String {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", Lv1String { a: "c20".to_string(), b: "c30".to_string() });
    m.get_mut("k").unwrap().a = source_string();
    sink_string(m["k"].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:39:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", Lv1String { a: "c20".to_string(), b: "c30".to_string() });
    m.get_mut("k").unwrap().a = source_string();
    sink_string(m["k"].b.clone());
}
