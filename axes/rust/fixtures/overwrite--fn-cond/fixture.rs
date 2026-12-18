use crate::rt::{p, sink, sink_string, source, source_string};

// overwrite--fn-cond: for each type a flow function and its control, which differs from it in one line.

fn note_int(r: &i64) {
    let _a = p("fixture.rs:5:4 note_int");
    let _ = format!("{}", r);
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut x = source();
    note_int(&x);
    let k = 0;
    if k > 0 {
        x = 30;
    }
    sink(x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let mut x = source();
    note_int(&x);
    let k = 1;
    if k > 0 {
        x = 30;
    }
    sink(x);
}

fn note_string(r: &String) {
    let _a = p("fixture.rs:32:4 note_string");
    let _ = format!("{}", r);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let mut x = source_string();
    note_string(&x);
    let k = 0;
    if k > 0 {
        x = "c30".to_string();
    }
    sink_string(x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:48:15 ctrl_string");
    let mut x = source_string();
    note_string(&x);
    let k = 1;
    if k > 0 {
        x = "c30".to_string();
    }
    sink_string(x);
}
