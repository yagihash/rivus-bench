use crate::rt::{p, sink, sink_string, source, source_string};

// passthru--macro-item: for each unit a flow function and its control, which differs from it in one line.

macro_rules! def_thru_int {
    ($f:ident) => {
        fn $f(v: i64) -> i64 {
            let _a = p("fixture.rs:7:9 thru_int");
            v
        }
    };
}

def_thru_int!(thru_int);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:16:15 flow_int");
    let a = source();
    let b = 20;
    sink(thru_int(a));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let a = source();
    let b = 20;
    sink(thru_int(b));
}

macro_rules! def_thru_string {
    ($f:ident) => {
        fn $f(v: String) -> String {
            let _a = p("fixture.rs:32:9 thru_string");
            v
        }
    };
}

def_thru_string!(thru_string);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(thru_string(a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:48:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(thru_string(b));
}
