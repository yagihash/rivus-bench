use crate::rt::{p, sink, sink_string, source, source_string};

// index--mapval-key-struct: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", ItmInt { a: source(), b: 20 });
    m.insert("k", ItmInt { a: 30, b: 20 });
    sink(m["j"].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", ItmInt { a: source(), b: 20 });
    m.insert("k", ItmInt { a: 30, b: 20 });
    sink(m["k"].a.clone());
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", ItmString { a: source_string(), b: "c20".to_string() });
    m.insert("k", ItmString { a: "c30".to_string(), b: "c20".to_string() });
    sink_string(m["j"].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:39:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", ItmString { a: source_string(), b: "c20".to_string() });
    m.insert("k", ItmString { a: "c30".to_string(), b: "c20".to_string() });
    sink_string(m["k"].a.clone());
}
