use crate::rt::{p, sink, sink_string, source, source_string};

// combo--inst-field: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    f: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:9:15 flow_int");
    let mut a = StInt { f: 30 };
    let mut b = StInt { f: 30 };
    a.f = source();
    b.f = 20;
    sink(a.f.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let mut a = StInt { f: 30 };
    let mut b = StInt { f: 30 };
    a.f = source();
    b.f = 20;
    sink(b.f.clone());
}

struct StString {
    f: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let mut a = StString { f: "c30".to_string() };
    let mut b = StString { f: "c30".to_string() };
    a.f = source_string();
    b.f = "c20".to_string();
    sink_string(a.f.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:40:15 ctrl_string");
    let mut a = StString { f: "c30".to_string() };
    let mut b = StString { f: "c30".to_string() };
    a.f = source_string();
    b.f = "c20".to_string();
    sink_string(b.f.clone());
}
