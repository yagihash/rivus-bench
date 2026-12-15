use crate::rt::{p, sink, sink_string, source, source_string};

// passthru--macro-item: for each unit a flow function and its control, which differs from it in one line.

macro_rules! def_thru {
    ($f:ident, $t:ty) => {
        fn $f(v: $t) -> $t {
            let _a = p("fixture.rs:7:9 thru");
            v
        }
    };
}

def_thru!(thru_int, i64);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:16:15 flow_int");
    let a = source();
    sink(thru_int(a));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    let a = source();
    sink(thru_int(20));
}

def_thru!(thru_string, String);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:30:15 flow_string");
    let a = source_string();
    sink_string(thru_string(a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    let a = source_string();
    sink_string(thru_string("c20".to_string()));
}
