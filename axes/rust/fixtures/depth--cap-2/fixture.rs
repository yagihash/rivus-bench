use crate::rt::{p, sink, sink_string, source, source_string};

// depth--cap-2: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let v = source();
    let k = 20;
    let f = || {
        let _a = p("fixture.rs:9:13 closure");
        v.clone()
    };
    let g = || {
        let _a = p("fixture.rs:13:13 closure");
        f()
    };
    sink(g());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:20:15 ctrl_int");
    let v = source();
    let k = 20;
    let f = || {
        let _a = p("fixture.rs:24:13 closure");
        k.clone()
    };
    let g = || {
        let _a = p("fixture.rs:28:13 closure");
        f()
    };
    sink(g());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:35:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let f = || {
        let _a = p("fixture.rs:39:13 closure");
        v.clone()
    };
    let g = || {
        let _a = p("fixture.rs:43:13 closure");
        f()
    };
    sink_string(g());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:50:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let f = || {
        let _a = p("fixture.rs:54:13 closure");
        k.clone()
    };
    let g = || {
        let _a = p("fixture.rs:58:13 closure");
        f()
    };
    sink_string(g());
}
