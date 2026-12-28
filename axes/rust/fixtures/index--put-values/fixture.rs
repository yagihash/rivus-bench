use crate::rt::{p, sink, sink_string, source, source_string};

// index--put-values: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut m = std::collections::HashMap::new();
    let mut n = std::collections::HashMap::new();
    m.insert("a", source());
    n.insert("a", 20);
    for x in m.values() {
        sink(x.clone());
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let mut m = std::collections::HashMap::new();
    let mut n = std::collections::HashMap::new();
    m.insert("a", source());
    n.insert("a", 20);
    for x in n.values() {
        sink(x.clone());
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let mut m = std::collections::HashMap::new();
    let mut n = std::collections::HashMap::new();
    m.insert("a", source_string());
    n.insert("a", "c20".to_string());
    for x in m.values() {
        sink_string(x.clone());
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    let mut m = std::collections::HashMap::new();
    let mut n = std::collections::HashMap::new();
    m.insert("a", source_string());
    n.insert("a", "c20".to_string());
    for x in n.values() {
        sink_string(x.clone());
    }
}
