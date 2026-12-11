use crate::rt::{p, sink, sink_string, source, source_string};

// index--map: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let m = std::collections::HashMap::from([("a", source()), ("b", 20)]);
    sink(m["a"].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:11:15 ctrl_int");
    let m = std::collections::HashMap::from([("a", source()), ("b", 20)]);
    sink(m["b"].clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:17:15 flow_string");
    let m = std::collections::HashMap::from([("a", source_string()), ("b", "c20".to_string())]);
    sink_string(m["a"].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:23:15 ctrl_string");
    let m = std::collections::HashMap::from([("a", source_string()), ("b", "c20".to_string())]);
    sink_string(m["b"].clone());
}
