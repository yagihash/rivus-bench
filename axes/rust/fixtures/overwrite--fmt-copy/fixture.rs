use crate::rt::{p, sink, sink_string, source, source_string};

// overwrite--fmt-copy: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut x = source();
    let _ = format!("{}", &x);
    let y = x.clone();
    x = 30;
    let _ = (&x, &y);
    sink(y);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:15:15 ctrl_int");
    let mut x = source();
    let _ = format!("{}", &x);
    let y = x.clone();
    x = 30;
    let _ = (&x, &y);
    sink(x);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:25:15 flow_string");
    let mut x = source_string();
    let _ = format!("{}", &x);
    let y = x.clone();
    x = "c30".to_string();
    let _ = (&x, &y);
    sink_string(y);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:35:15 ctrl_string");
    let mut x = source_string();
    let _ = format!("{}", &x);
    let y = x.clone();
    x = "c30".to_string();
    let _ = (&x, &y);
    sink_string(x);
}
