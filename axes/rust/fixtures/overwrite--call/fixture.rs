use crate::rt::{p, sink, sink_string, source, source_string};

// overwrite--call: for each type a flow function and its control, which differs from it in one line.

fn replace_int(old: i64, v: i64) -> i64 {
    let _a = p("fixture.rs:5:4 replace_int");
    v
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut x = source();
    let mut y = 20;
    y = replace_int(y, 30);
    sink(x);
    let _ = y;
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let mut x = source();
    let mut y = 20;
    x = replace_int(x, 30);
    sink(x);
    let _ = y;
}

fn replace_string(old: String, v: String) -> String {
    let _a = p("fixture.rs:28:4 replace_string");
    v
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let mut x = source_string();
    let mut y = "c20".to_string();
    y = replace_string(y, "c30".to_string());
    sink_string(x);
    let _ = y;
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:42:15 ctrl_string");
    let mut x = source_string();
    let mut y = "c20".to_string();
    x = replace_string(x, "c30".to_string());
    sink_string(x);
    let _ = y;
}
