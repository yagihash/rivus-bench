use crate::rt::{p, sink, sink_string, source, source_string};

// field--mapval-get: for each type a flow function and its control, which differs from it in one line.

struct MvInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", MvInt { a: source(), b: 20 });
    let v = m.get("k").unwrap();
    sink(v.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", MvInt { a: source(), b: 20 });
    let v = m.get("k").unwrap();
    sink(v.b.clone());
}

struct MvString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", MvString { a: source_string(), b: "c20".to_string() });
    let v = m.get("k").unwrap();
    sink_string(v.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:39:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", MvString { a: source_string(), b: "c20".to_string() });
    let v = m.get("k").unwrap();
    sink_string(v.b.clone());
}
