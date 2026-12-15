use crate::rt::{p, sink, sink_string, source, source_string};

// combo--alias-key-direct: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    f: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:9:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StInt { f: 30 });
    m.insert("k", StInt { f: 30 });
    m.get_mut("j").unwrap().f = source();
    sink(m["j"].f.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StInt { f: 30 });
    m.insert("k", StInt { f: 30 });
    m.get_mut("j").unwrap().f = source();
    sink(m["k"].f.clone());
}

struct StString {
    f: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StString { f: "c30".to_string() });
    m.insert("k", StString { f: "c30".to_string() });
    m.get_mut("j").unwrap().f = source_string();
    sink_string(m["j"].f.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:40:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", StString { f: "c30".to_string() });
    m.insert("k", StString { f: "c30".to_string() });
    m.get_mut("j").unwrap().f = source_string();
    sink_string(m["k"].f.clone());
}
