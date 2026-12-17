use crate::rt::{p, sink, sink_string, source, source_string};

// index--mapval-key-call: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

fn pick_int(m: &std::collections::BTreeMap<&str, ItmInt>, k: &str) -> i64 {
    let _a = p("fixture.rs:10:4 pick_int");
    m[k].a.clone()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", ItmInt { a: source(), b: 20 });
    m.insert("k", ItmInt { a: 30, b: 20 });
    sink(pick_int(&m, "j"));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", ItmInt { a: source(), b: 20 });
    m.insert("k", ItmInt { a: 30, b: 20 });
    sink(pick_int(&m, "k"));
}

struct ItmString {
    a: String,
    b: String,
}

fn pick_string(m: &std::collections::BTreeMap<&str, ItmString>, k: &str) -> String {
    let _a = p("fixture.rs:36:4 pick_string");
    m[k].a.clone()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", ItmString { a: source_string(), b: "c20".to_string() });
    m.insert("k", ItmString { a: "c30".to_string(), b: "c20".to_string() });
    sink_string(pick_string(&m, "j"));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:49:15 ctrl_string");
    let mut m = std::collections::BTreeMap::new();
    m.insert("j", ItmString { a: source_string(), b: "c20".to_string() });
    m.insert("k", ItmString { a: "c30".to_string(), b: "c20".to_string() });
    sink_string(pick_string(&m, "k"));
}
