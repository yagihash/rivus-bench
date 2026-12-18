use crate::rt::{p, sink, sink_string, source, source_string};

// overwrite--noref-cond: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut x = source();
    let k = 0;
    if k > 0 {
        x = 30;
    }
    sink(x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:15:15 ctrl_int");
    let mut x = source();
    let k = 1;
    if k > 0 {
        x = 30;
    }
    sink(x);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:25:15 flow_string");
    let mut x = source_string();
    let k = 0;
    if k > 0 {
        x = "c30".to_string();
    }
    sink_string(x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:35:15 ctrl_string");
    let mut x = source_string();
    let k = 1;
    if k > 0 {
        x = "c30".to_string();
    }
    sink_string(x);
}
