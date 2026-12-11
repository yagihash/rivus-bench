use crate::rt::{p, sink, sink_string, source, source_string};

// overwrite--local: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut x = source();
    let mut y = 20;
    y = 30;
    sink(x);
    let _ = y;
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:14:15 ctrl_int");
    let mut x = source();
    let mut y = 20;
    x = 30;
    sink(x);
    let _ = y;
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:23:15 flow_string");
    let mut x = source_string();
    let mut y = "c20".to_string();
    y = "c30".to_string();
    sink_string(x);
    let _ = y;
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:32:15 ctrl_string");
    let mut x = source_string();
    let mut y = "c20".to_string();
    x = "c30".to_string();
    sink_string(x);
    let _ = y;
}
