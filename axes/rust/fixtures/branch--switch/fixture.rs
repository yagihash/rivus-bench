use crate::rt::{p, sink, sink_string, source, source_string};

// branch--switch: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let x: i64;
    match 1 {
        1 => x = source(),
        _ => x = 20,
    }
    sink(x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:15:15 ctrl_int");
    let x: i64;
    match 2 {
        1 => x = source(),
        _ => x = 20,
    }
    sink(x);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:25:15 flow_string");
    let x: String;
    match 1 {
        1 => x = source_string(),
        _ => x = "c20".to_string(),
    }
    sink_string(x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:35:15 ctrl_string");
    let x: String;
    match 2 {
        1 => x = source_string(),
        _ => x = "c20".to_string(),
    }
    sink_string(x);
}
