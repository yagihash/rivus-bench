use crate::rt::{p, sink, sink_string, source, source_string};

// overwrite--ref: for each type a flow function and its control, which differs from it in one line.

fn set_int(r: &mut i64, v: i64) {
    let _a = p("fixture.rs:5:4 set_int");
    *r = v;
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut x = source();
    let mut y = 20;
    set_int(&mut y, 30);
    sink(x);
    let _ = y;
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let mut x = source();
    let mut y = 20;
    set_int(&mut x, 30);
    sink(x);
    let _ = y;
}

fn set_string(r: &mut String, v: String) {
    let _a = p("fixture.rs:28:4 set_string");
    *r = v;
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let mut x = source_string();
    let mut y = "c20".to_string();
    set_string(&mut y, "c30".to_string());
    sink_string(x);
    let _ = y;
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:42:15 ctrl_string");
    let mut x = source_string();
    let mut y = "c20".to_string();
    set_string(&mut x, "c30".to_string());
    sink_string(x);
    let _ = y;
}
