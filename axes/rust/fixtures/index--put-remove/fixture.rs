use crate::rt::{p, sink, sink_string, source, source_string};

// index--put-remove: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let v = source();
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", 20);
    sink(m.remove("a").unwrap());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:14:15 ctrl_int");
    let v = source();
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", 20);
    sink(m.remove("b").unwrap());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:23:15 flow_string");
    let v = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", "c20".to_string());
    sink_string(m.remove("a").unwrap());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:32:15 ctrl_string");
    let v = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", "c20".to_string());
    sink_string(m.remove("b").unwrap());
}
