use crate::rt::{p, sink, sink_string, source, source_string};

// nested--macro-collapse: for each unit a flow function and its control, which differs from it in one line.

fn on_int(v: i64) -> i64 {
    let _a = p("fixture.rs:5:4 on_int");
    v
}

#[collapse_debuginfo(yes)]
macro_rules! inner_int {
    ($v:expr) => {
        on_int($v)
    };
}

#[collapse_debuginfo(yes)]
macro_rules! outer_int {
    ($v:expr) => {
        inner_int!($v)
    };
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:24:15 flow_int");
    let a = source();
    sink(outer_int!(a));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:30:15 ctrl_int");
    let a = source();
    sink(outer_int!(20));
}

fn on_string(v: String) -> String {
    let _a = p("fixture.rs:36:4 on_string");
    v
}

#[collapse_debuginfo(yes)]
macro_rules! inner_string {
    ($v:expr) => {
        on_string($v)
    };
}

#[collapse_debuginfo(yes)]
macro_rules! outer_string {
    ($v:expr) => {
        inner_string!($v)
    };
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:55:15 flow_string");
    let a = source_string();
    sink_string(outer_string!(a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:61:15 ctrl_string");
    let a = source_string();
    sink_string(outer_string!("c20".to_string()));
}
