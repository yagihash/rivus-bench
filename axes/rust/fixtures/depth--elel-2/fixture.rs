use crate::rt::{p, sink, sink_string, source, source_string};

// depth--elel-2: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut xs = vec![vec![20, 30], vec![20, 30]];
    xs[0][0] = source();
    sink(xs[0][0].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:12:15 ctrl_int");
    let mut xs = vec![vec![20, 30], vec![20, 30]];
    xs[0][0] = source();
    sink(xs[0][1].clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:19:15 flow_string");
    let mut xs = vec![vec!["c20".to_string(), "c30".to_string()], vec!["c20".to_string(), "c30".to_string()]];
    xs[0][0] = source_string();
    sink_string(xs[0][0].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:26:15 ctrl_string");
    let mut xs = vec![vec!["c20".to_string(), "c30".to_string()], vec!["c20".to_string(), "c30".to_string()]];
    xs[0][0] = source_string();
    sink_string(xs[0][1].clone());
}
