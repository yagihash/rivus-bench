use crate::rt::{p, sink, sink_string, source, source_string};

// overwrite--fmt-cond: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut x = source();
    let _ = format!("{}", &x);
    let k = 0;
    if k > 0 {
        x = 30;
    }
    sink(x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let mut x = source();
    let _ = format!("{}", &x);
    let k = 1;
    if k > 0 {
        x = 30;
    }
    sink(x);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let mut x = source_string();
    let _ = format!("{}", &x);
    let k = 0;
    if k > 0 {
        x = "c30".to_string();
    }
    sink_string(x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    let mut x = source_string();
    let _ = format!("{}", &x);
    let k = 1;
    if k > 0 {
        x = "c30".to_string();
    }
    sink_string(x);
}
