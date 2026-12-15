use crate::rt::{p, sink, sink_string, source, source_string};

// alias--call: for each type a flow function and its control, which differs from it in one line.

fn set_int(r: &mut i64, v: i64) {
    let _a = p("fixture.rs:5:4 set_int");
    *r = v;
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut a = 20;
    let b = 30;
    set_int(&mut a, source());
    let _ = &b;
    sink(a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let mut a = 20;
    let b = 30;
    set_int(&mut a, source());
    let _ = &b;
    sink(b.clone());
}

fn set_string(r: &mut String, v: String) {
    let _a = p("fixture.rs:28:4 set_string");
    *r = v;
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let mut a = "c20".to_string();
    let b = "c30".to_string();
    set_string(&mut a, source_string());
    let _ = &b;
    sink_string(a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:42:15 ctrl_string");
    let mut a = "c20".to_string();
    let b = "c30".to_string();
    set_string(&mut a, source_string());
    let _ = &b;
    sink_string(b.clone());
}
