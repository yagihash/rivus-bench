use crate::rt::{p, sink, sink_string, source, source_string};

// index--put-param: for each type a flow function and its control, which differs from it in one line.

fn via_int(v: i64, w: i64) -> i64 {
    let _a = p("fixture.rs:5:4 via_int");
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", w);
    m.get("a").unwrap().clone()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:13:15 flow_int");
    sink(via_int(source(), 20));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    sink(via_int(20, source()));
}

fn via_string(v: String, w: String) -> String {
    let _a = p("fixture.rs:23:4 via_string");
    let mut m = std::collections::HashMap::new();
    m.insert("a", v);
    m.insert("b", w);
    m.get("a").unwrap().clone()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    sink_string(via_string(source_string(), "c20".to_string()));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    sink_string(via_string("c20".to_string(), source_string()));
}
