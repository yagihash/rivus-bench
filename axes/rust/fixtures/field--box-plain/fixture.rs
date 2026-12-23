use crate::rt::{p, sink, sink_string, source, source_string};

// field--box-plain: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    a: i64,
    b: i64,
}

struct SlotInt {
    n: StInt,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let m = SlotInt { n: StInt { a: source(), b: 20 } };
    sink(m.n.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:20:15 ctrl_int");
    let m = SlotInt { n: StInt { a: source(), b: 20 } };
    sink(m.n.b.clone());
}

struct StString {
    a: String,
    b: String,
}

struct SlotString {
    n: StString,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:35:15 flow_string");
    let m = SlotString { n: StString { a: source_string(), b: "c20".to_string() } };
    sink_string(m.n.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:41:15 ctrl_string");
    let m = SlotString { n: StString { a: source_string(), b: "c20".to_string() } };
    sink_string(m.n.b.clone());
}
