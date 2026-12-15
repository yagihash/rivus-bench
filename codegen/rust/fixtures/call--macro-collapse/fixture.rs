use crate::rt::{p, sink, sink_string, source, source_string};

// call--macro-collapse: for each unit a flow function and its control, which differs from it in one line.

fn on_int(v: i64) -> i64 {
    let _a = p("fixture.rs:5:4 on_int");
    v
}

#[collapse_debuginfo(yes)]
macro_rules! call_int {
    ($v:expr) => {
        on_int($v)
    };
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let a = source();
    let b = 20;
    sink(call_int!(a));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let a = source();
    let b = 20;
    sink(call_int!(b));
}

fn on_string(v: String) -> String {
    let _a = p("fixture.rs:31:4 on_string");
    v
}

#[collapse_debuginfo(yes)]
macro_rules! call_string {
    ($v:expr) => {
        on_string($v)
    };
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(call_string!(a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:50:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(call_string!(b));
}
