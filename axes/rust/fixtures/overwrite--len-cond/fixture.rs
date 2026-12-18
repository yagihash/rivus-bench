use crate::rt::{p, sink, sink_string, source, source_string};

// overwrite--len-cond: for each type a flow function and its control, which differs from it in one line.

fn size_int(r: &i64) -> usize {
    let _a = p("fixture.rs:5:4 size_int");
    format!("{}", r).len()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut x = source();
    let _ = size_int(&x);
    let k = 0;
    if k > 0 {
        x = 30;
    }
    sink(x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let mut x = source();
    let _ = size_int(&x);
    let k = 1;
    if k > 0 {
        x = 30;
    }
    sink(x);
}

fn size_string(r: &String) -> usize {
    let _a = p("fixture.rs:32:4 size_string");
    format!("{}", r).len()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let mut x = source_string();
    let _ = size_string(&x);
    let k = 0;
    if k > 0 {
        x = "c30".to_string();
    }
    sink_string(x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:48:15 ctrl_string");
    let mut x = source_string();
    let _ = size_string(&x);
    let k = 1;
    if k > 0 {
        x = "c30".to_string();
    }
    sink_string(x);
}
