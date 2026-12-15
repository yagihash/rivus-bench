use crate::rt::{p, sink, sink_string, source, source_string};

// depth--cap-1: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let v = source();
    let k = 20;
    let f = || {
        let _a = p("fixture.rs:9:13 closure");
        v.clone()
    };
    sink(f());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let v = source();
    let k = 20;
    let f = || {
        let _a = p("fixture.rs:20:13 closure");
        k.clone()
    };
    sink(f());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let f = || {
        let _a = p("fixture.rs:31:13 closure");
        v.clone()
    };
    sink_string(f());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let f = || {
        let _a = p("fixture.rs:42:13 closure");
        k.clone()
    };
    sink_string(f());
}
