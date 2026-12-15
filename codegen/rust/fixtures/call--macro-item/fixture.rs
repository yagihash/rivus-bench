use crate::rt::{p, sink, sink_string, source, source_string};

// call--macro-item: for each unit a flow function and its control, which differs from it in one line.

fn on_int(v: i64) -> i64 {
    let _a = p("fixture.rs:5:4 on_int");
    v
}

macro_rules! def_call_int {
    ($f:ident) => {
        fn $f(v: i64) -> i64 {
            let _a = p("fixture.rs:12:9 call_int");
            on_int(v)
        }
    };
}

def_call_int!(call_int);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:21:15 flow_int");
    let a = source();
    sink(call_int(a));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:27:15 ctrl_int");
    let a = source();
    sink(call_int(20));
}

fn on_string(v: String) -> String {
    let _a = p("fixture.rs:33:4 on_string");
    v
}

macro_rules! def_call_string {
    ($f:ident) => {
        fn $f(v: String) -> String {
            let _a = p("fixture.rs:40:9 call_string");
            on_string(v)
        }
    };
}

def_call_string!(call_string);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:49:15 flow_string");
    let a = source_string();
    sink_string(call_string(a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:55:15 ctrl_string");
    let a = source_string();
    sink_string(call_string("c20".to_string()));
}
