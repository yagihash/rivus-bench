use crate::rt::{p, sink, sink_string, source, source_string};

// alias--local: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut a = 20;
    let b = 30;
    let p = &mut a;
    *p = source();
    let _ = &b;
    sink(a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:15:15 ctrl_int");
    let mut a = 20;
    let b = 30;
    let p = &mut a;
    *p = source();
    let _ = &b;
    sink(b.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:25:15 flow_string");
    let mut a = "c20".to_string();
    let b = "c30".to_string();
    let p = &mut a;
    *p = source_string();
    let _ = &b;
    sink_string(a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:35:15 ctrl_string");
    let mut a = "c20".to_string();
    let b = "c30".to_string();
    let p = &mut a;
    *p = source_string();
    let _ = &b;
    sink_string(b.clone());
}
