use crate::rt::{p, sink, sink_string, source, source_string};

// depth--elel-3: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut xs = vec![std::collections::HashMap::new(), std::collections::HashMap::new()];
    xs[0].insert("a", source());
    xs[0].insert("b", 20);
    sink(xs[0]["a"].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:13:15 ctrl_int");
    let mut xs = vec![std::collections::HashMap::new(), std::collections::HashMap::new()];
    xs[0].insert("a", source());
    xs[0].insert("b", 20);
    sink(xs[0]["b"].clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:21:15 flow_string");
    let mut xs = vec![std::collections::HashMap::new(), std::collections::HashMap::new()];
    xs[0].insert("a", source_string());
    xs[0].insert("b", "c20".to_string());
    sink_string(xs[0]["a"].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:29:15 ctrl_string");
    let mut xs = vec![std::collections::HashMap::new(), std::collections::HashMap::new()];
    xs[0].insert("a", source_string());
    xs[0].insert("b", "c20".to_string());
    sink_string(xs[0]["b"].clone());
}
