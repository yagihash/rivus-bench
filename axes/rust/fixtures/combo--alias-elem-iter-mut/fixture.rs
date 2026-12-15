use crate::rt::{p, sink, sink_string, source, source_string};

// combo--alias-elem-iter-mut: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut a = 20;
    let mut b = 30;
    let mut xs = vec![&mut a];
    for p in xs.iter_mut() {
        **p = source();
    }
    sink(a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let mut a = 20;
    let mut b = 30;
    let mut xs = vec![&mut b];
    for p in xs.iter_mut() {
        **p = source();
    }
    sink(a.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let mut a = "c20".to_string();
    let mut b = "c30".to_string();
    let mut xs = vec![&mut a];
    for p in xs.iter_mut() {
        **p = source_string();
    }
    sink_string(a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    let mut a = "c20".to_string();
    let mut b = "c30".to_string();
    let mut xs = vec![&mut b];
    for p in xs.iter_mut() {
        **p = source_string();
    }
    sink_string(a.clone());
}
