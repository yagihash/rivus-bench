use crate::rt::{p, sink, sink_string, source, source_string};

macro_rules! def_thru {
    ($f:ident, $t:ty) => {
        fn $f(v: $t) -> $t {
            let _a = p("fixture.rs:5:9 thru");
            v
        }
    };
}

// passthru--macro-item: for each unit a flow function and its control, which differs from it in one line.

def_thru!(thru_int, i64);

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

def_thru!(thru_string, String);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:32:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(thru_string(a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:39:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(thru_string(b));
}
