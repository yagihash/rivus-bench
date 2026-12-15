use crate::rt::{p, sink, sink_string, source, source_string};

// combo--alias-key-ref: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    f: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:9:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StInt { f: 30 });
    m.insert("k", StInt { f: 30 });
    let p = m.get_mut("j").unwrap();
    p.f = source();
    sink(m["j"].f.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StInt { f: 30 });
    m.insert("k", StInt { f: 30 });
    let p = m.get_mut("j").unwrap();
    p.f = source();
    sink(m["k"].f.clone());
}

struct StString {
    f: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StString { f: "c30".to_string() });
    m.insert("k", StString { f: "c30".to_string() });
    let p = m.get_mut("j").unwrap();
    p.f = source_string();
    sink_string(m["j"].f.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:43:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StString { f: "c30".to_string() });
    m.insert("k", StString { f: "c30".to_string() });
    let p = m.get_mut("j").unwrap();
    p.f = source_string();
    sink_string(m["k"].f.clone());
}
