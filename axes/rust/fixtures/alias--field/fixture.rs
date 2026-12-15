use crate::rt::{p, sink, sink_string, source, source_string};

// alias--field: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut s = StInt { a: 20, b: 30 };
    let p = &mut s.a;
    *p = source();
    sink(s.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let mut s = StInt { a: 20, b: 30 };
    let p = &mut s.a;
    *p = source();
    sink(s.b.clone());
}

struct StString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let mut s = StString { a: "c20".to_string(), b: "c30".to_string() };
    let p = &mut s.a;
    *p = source_string();
    sink_string(s.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:39:15 ctrl_string");
    let mut s = StString { a: "c20".to_string(), b: "c30".to_string() };
    let p = &mut s.a;
    *p = source_string();
    sink_string(s.b.clone());
}
