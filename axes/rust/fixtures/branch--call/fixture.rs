use crate::rt::{p, sink, sink_string, source, source_string};

// branch--call: for each type a flow function and its control, which differs from it in one line.

fn pick_int(c: bool, a: i64, b: i64) -> i64 {
    let _a = p("fixture.rs:5:4 pick_int");
    if c {
        a
    } else {
        b
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let x = pick_int(true, source(), 20);
    sink(x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:20:15 ctrl_int");
    let x = pick_int(false, source(), 20);
    sink(x);
}

fn pick_string(c: bool, a: String, b: String) -> String {
    let _a = p("fixture.rs:26:4 pick_string");
    if c {
        a
    } else {
        b
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:35:15 flow_string");
    let x = pick_string(true, source_string(), "c20".to_string());
    sink_string(x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:41:15 ctrl_string");
    let x = pick_string(false, source_string(), "c20".to_string());
    sink_string(x);
}
