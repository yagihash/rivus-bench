use crate::rt::{p, sink, sink_string, source, source_string};

// combo--alias-key-iter: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    f: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:9:15 flow_int");
    let s = source();
    let c = 20;
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StInt { f: 30 });
    m.insert("k", StInt { f: 30 });
    for (_, v) in m.iter_mut() {
        v.f = s.clone();
    }
    sink(m["k"].f.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    let s = source();
    let c = 20;
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StInt { f: 30 });
    m.insert("k", StInt { f: 30 });
    for (_, v) in m.iter_mut() {
        v.f = c.clone();
    }
    sink(m["k"].f.clone());
}

struct StString {
    f: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let s = source_string();
    let c = "c20".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StString { f: "c30".to_string() });
    m.insert("k", StString { f: "c30".to_string() });
    for (_, v) in m.iter_mut() {
        v.f = s.clone();
    }
    sink_string(m["k"].f.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:52:15 ctrl_string");
    let s = source_string();
    let c = "c20".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StString { f: "c30".to_string() });
    m.insert("k", StString { f: "c30".to_string() });
    for (_, v) in m.iter_mut() {
        v.f = c.clone();
    }
    sink_string(m["k"].f.clone());
}
