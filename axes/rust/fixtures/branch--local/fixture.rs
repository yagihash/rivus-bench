use crate::rt::{p, sink, sink_string, source, source_string};

// branch--local: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let x: i64;
    if true {
        x = source();
    } else {
        x = 20;
    }
    sink(x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let x: i64;
    if false {
        x = source();
    } else {
        x = 20;
    }
    sink(x);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let x: String;
    if true {
        x = source_string();
    } else {
        x = "c20".to_string();
    }
    sink_string(x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    let x: String;
    if false {
        x = source_string();
    } else {
        x = "c20".to_string();
    }
    sink_string(x);
}
