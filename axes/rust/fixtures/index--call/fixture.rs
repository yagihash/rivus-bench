use crate::rt::{p, sink, sink_string, source, source_string};

// index--call: for each type a flow function and its control, which differs from it in one line.

fn at_int(xs: &[i64], i: usize) -> i64 {
    let _a = p("fixture.rs:5:4 at_int");
    xs[i].clone()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let xs = [source(), 20];
    sink(at_int(&xs, 0));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let xs = [source(), 20];
    sink(at_int(&xs, 1));
}

fn at_string(xs: &[String], i: usize) -> String {
    let _a = p("fixture.rs:22:4 at_string");
    xs[i].clone()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let xs = [source_string(), "c20".to_string()];
    sink_string(at_string(&xs, 0));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:33:15 ctrl_string");
    let xs = [source_string(), "c20".to_string()];
    sink_string(at_string(&xs, 1));
}
