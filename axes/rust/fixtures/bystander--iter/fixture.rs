use crate::rt::{p, sink, sink_string, source, source_string};

// bystander--iter: for each type a flow function and its control, which differs from it in one line.

struct IdleInt;

impl Iterator for IdleInt {
    type Item = i64;

    fn next(&mut self) -> Option<i64> {
        let _a = p("fixture.rs:10:8 next");
        None
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:16:15 flow_int");
    let m = std::collections::HashMap::from([("a", source())]);
    let n = std::collections::HashMap::from([("a", 20)]);
    for e in m.iter() {
        sink(e.1.clone());
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let m = std::collections::HashMap::from([("a", source())]);
    let n = std::collections::HashMap::from([("a", 20)]);
    for e in n.iter() {
        sink(e.1.clone());
    }
}

struct IdleString;

impl Iterator for IdleString {
    type Item = String;

    fn next(&mut self) -> Option<String> {
        let _a = p("fixture.rs:39:8 next");
        None
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let m = std::collections::HashMap::from([("a", source_string())]);
    let n = std::collections::HashMap::from([("a", "c20".to_string())]);
    for e in m.iter() {
        sink_string(e.1.clone());
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:54:15 ctrl_string");
    let m = std::collections::HashMap::from([("a", source_string())]);
    let n = std::collections::HashMap::from([("a", "c20".to_string())]);
    for e in n.iter() {
        sink_string(e.1.clone());
    }
}
