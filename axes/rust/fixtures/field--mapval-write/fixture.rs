use crate::rt::{p, sink, sink_string, source, source_string};

// field--mapval-write: for each type a flow function and its control, which differs from it in one line.

struct MvInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.entry("k").or_insert(MvInt { a: 30, b: 20 }).a = source();
    sink(m["k"].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.entry("k").or_insert(MvInt { a: 30, b: 20 }).a = source();
    sink(m["k"].b.clone());
}

struct MvString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:29:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.entry("k").or_insert(MvString { a: "c30".to_string(), b: "c20".to_string() }).a = source_string();
    sink_string(m["k"].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.entry("k").or_insert(MvString { a: "c30".to_string(), b: "c20".to_string() }).a = source_string();
    sink_string(m["k"].b.clone());
}
