use crate::rt::{p, sink, sink_string, source, source_string};

// passthru--macro-rules: for each unit a flow function and its control, which differs from it in one line.

macro_rules! thru {
    ($v:expr) => {
        $v
    };
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:11:15 flow_int");
    let a = source();
    sink(thru!(a));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let a = source();
    sink(thru!(20));
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:23:15 flow_string");
    let a = source_string();
    sink_string(thru!(a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:29:15 ctrl_string");
    let a = source_string();
    sink_string(thru!("c20".to_string()));
}
