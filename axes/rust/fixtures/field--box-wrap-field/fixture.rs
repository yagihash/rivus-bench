use crate::rt::{p, sink, sink_string, source, source_string};

// field--box-wrap-field: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    a: i64,
    b: i64,
}

struct SlotInt<T> {
    n: T,
}

fn wrap_int<T>(s: T) -> SlotInt<T> {
    let _a = p("fixture.rs:14:4 wrap_int");
    SlotInt { n: s }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:19:15 flow_int");
    let m = wrap_int(StInt { a: source(), b: 20 });
    let m2 = wrap_int(StInt { a: 20, b: 30 });
    sink(m.n.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:26:15 ctrl_int");
    let m = wrap_int(StInt { a: source(), b: 20 });
    let m2 = wrap_int(StInt { a: 20, b: 30 });
    sink(m2.n.a.clone());
}

struct StString {
    a: String,
    b: String,
}

struct SlotString<T> {
    n: T,
}

fn wrap_string<T>(s: T) -> SlotString<T> {
    let _a = p("fixture.rs:42:4 wrap_string");
    SlotString { n: s }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:47:15 flow_string");
    let m = wrap_string(StString { a: source_string(), b: "c20".to_string() });
    let m2 = wrap_string(StString { a: "c20".to_string(), b: "c30".to_string() });
    sink_string(m.n.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:54:15 ctrl_string");
    let m = wrap_string(StString { a: source_string(), b: "c20".to_string() });
    let m2 = wrap_string(StString { a: "c20".to_string(), b: "c30".to_string() });
    sink_string(m2.n.a.clone());
}
