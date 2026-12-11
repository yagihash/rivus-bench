use crate::rt::{p, sink, sink_string, source, source_string};

// closure--local: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let f = || {
        let _a = p("fixture.rs:7:13 closure");
        source()
    };
    let g = || {
        let _a = p("fixture.rs:11:13 closure");
        20
    };
    sink(f());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let f = || {
        let _a = p("fixture.rs:20:13 closure");
        source()
    };
    let g = || {
        let _a = p("fixture.rs:24:13 closure");
        20
    };
    sink(g());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let f = || {
        let _a = p("fixture.rs:33:13 closure");
        source_string()
    };
    let g = || {
        let _a = p("fixture.rs:37:13 closure");
        "c20".to_string()
    };
    sink_string(f());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    let f = || {
        let _a = p("fixture.rs:46:13 closure");
        source_string()
    };
    let g = || {
        let _a = p("fixture.rs:50:13 closure");
        "c20".to_string()
    };
    sink_string(g());
}
