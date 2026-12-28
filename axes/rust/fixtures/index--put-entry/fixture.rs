use crate::rt::{p, sink, sink_string, source, source_string};

// index--put-entry: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let v = source();
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", 20);
    sink(m.entry("a").or_insert(30).clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:14:15 ctrl_int");
    let v = source();
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", 20);
    sink(m.entry("b").or_insert(30).clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:23:15 flow_string");
    let v = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", "c20".to_string());
    sink_string(m.entry("a").or_insert("c30".to_string()).clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:32:15 ctrl_string");
    let v = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", "c20".to_string());
    sink_string(m.entry("b").or_insert("c30".to_string()).clone());
}
