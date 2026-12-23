use crate::rt::{p, sink, sink_string, source, source_string};

// field--box-set-field: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    a: i64,
    b: i64,
}

struct SlotInt<T> {
    n: T,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let mut m = SlotInt { n: StInt { a: 20, b: 30 } };
    m.n = StInt { a: source(), b: 20 };
    sink(m.n.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let mut m = SlotInt { n: StInt { a: 20, b: 30 } };
    m.n = StInt { a: source(), b: 20 };
    sink(m.n.b.clone());
}

struct StString {
    a: String,
    b: String,
}

struct SlotString<T> {
    n: T,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let mut m = SlotString { n: StString { a: "c20".to_string(), b: "c30".to_string() } };
    m.n = StString { a: source_string(), b: "c20".to_string() };
    sink_string(m.n.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    let mut m = SlotString { n: StString { a: "c20".to_string(), b: "c30".to_string() } };
    m.n = StString { a: source_string(), b: "c20".to_string() };
    sink_string(m.n.b.clone());
}
