use crate::rt::{p, sink, sink_string, source, source_string};

// combo--alias-elem-pop: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut a = 20;
    let mut b = 30;
    let mut xs = Vec::new();
    xs.push(&mut a);
    if let Some(p) = xs.pop() {
        *p = source();
    }
    sink(a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let mut a = 20;
    let mut b = 30;
    let mut xs = Vec::new();
    xs.push(&mut b);
    if let Some(p) = xs.pop() {
        *p = source();
    }
    sink(a.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:29:15 flow_string");
    let mut a = "c20".to_string();
    let mut b = "c30".to_string();
    let mut xs = Vec::new();
    xs.push(&mut a);
    if let Some(p) = xs.pop() {
        *p = source_string();
    }
    sink_string(a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:41:15 ctrl_string");
    let mut a = "c20".to_string();
    let mut b = "c30".to_string();
    let mut xs = Vec::new();
    xs.push(&mut b);
    if let Some(p) = xs.pop() {
        *p = source_string();
    }
    sink_string(a.clone());
}
