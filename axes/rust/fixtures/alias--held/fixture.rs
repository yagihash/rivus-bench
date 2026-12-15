use crate::rt::{p, sink, sink_string, source, source_string};

// alias--held: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut a = 20;
    let mut b = 30;
    let mut ps = vec![&mut a, &mut b];
    *ps[0] = source();
    sink(a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:14:15 ctrl_int");
    let mut a = 20;
    let mut b = 30;
    let mut ps = vec![&mut a, &mut b];
    *ps[0] = source();
    sink(b.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:23:15 flow_string");
    let mut a = "c20".to_string();
    let mut b = "c30".to_string();
    let mut ps = vec![&mut a, &mut b];
    *ps[0] = source_string();
    sink_string(a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:32:15 ctrl_string");
    let mut a = "c20".to_string();
    let mut b = "c30".to_string();
    let mut ps = vec![&mut a, &mut b];
    *ps[0] = source_string();
    sink_string(b.clone());
}
