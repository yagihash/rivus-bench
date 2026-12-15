use crate::rt::{p, sink, sink_string, source, source_string};

// combo--elem-field-val: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let xs = vec![(20, source())];
    sink(xs[0].1.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:11:15 ctrl_int");
    let xs = vec![(20, source())];
    sink(xs[0].0.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:17:15 flow_string");
    let xs = vec![("c20".to_string(), source_string())];
    sink_string(xs[0].1.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:23:15 ctrl_string");
    let xs = vec![("c20".to_string(), source_string())];
    sink_string(xs[0].0.clone());
}
