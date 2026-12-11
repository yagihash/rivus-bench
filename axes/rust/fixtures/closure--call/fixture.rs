use crate::rt::{p, sink, sink_string, source, source_string};

// closure--call: for each type a flow function and its control, which differs from it in one line.

fn capture_int(v: i64) -> Box<dyn Fn() -> i64> {
    let _a = p("fixture.rs:5:4 capture_int");
    Box::new(move || {
        let _a = p("fixture.rs:7:19 closure");
        v.clone()
    })
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:13:15 flow_int");
    let f: Box<dyn Fn() -> i64> = capture_int(source());
    let g: Box<dyn Fn() -> i64> = capture_int(20);
    sink(f());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:20:15 ctrl_int");
    let f: Box<dyn Fn() -> i64> = capture_int(source());
    let g: Box<dyn Fn() -> i64> = capture_int(20);
    sink(g());
}

fn capture_string(v: String) -> Box<dyn Fn() -> String> {
    let _a = p("fixture.rs:27:4 capture_string");
    Box::new(move || {
        let _a = p("fixture.rs:29:19 closure");
        v.clone()
    })
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:35:15 flow_string");
    let f: Box<dyn Fn() -> String> = capture_string(source_string());
    let g: Box<dyn Fn() -> String> = capture_string("c20".to_string());
    sink_string(f());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:42:15 ctrl_string");
    let f: Box<dyn Fn() -> String> = capture_string(source_string());
    let g: Box<dyn Fn() -> String> = capture_string("c20".to_string());
    sink_string(g());
}
