use crate::rt::{p, sink, sink_string, source, source_string};

macro_rules! thru {
    ($v:expr) => {
        $v
    };
}

// passthru--macro-rules: for each unit a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:11:15 flow_int");
    let a = source();
    let b = 20;
    sink(thru!(a));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let a = source();
    let b = 20;
    sink(thru!(b));
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:25:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(thru!(a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:32:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    sink_string(thru!(b));
}
