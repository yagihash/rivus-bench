use crate::rt::{p, sink, sink_string, source, source_string};

// field--box-wrap-get: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    a: i64,
    b: i64,
}

struct SlotInt<T> {
    n: T,
}

impl<T> SlotInt<T> {
    fn get(&self) -> &T {
        let _a = p("fixture.rs:15:8 get");
        &self.n
    }
}

fn wrap_int<T>(s: T) -> SlotInt<T> {
    let _a = p("fixture.rs:21:4 wrap_int");
    SlotInt { n: s }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:26:15 flow_int");
    let m = wrap_int(StInt { a: source(), b: 20 });
    sink(m.get().a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    let m = wrap_int(StInt { a: source(), b: 20 });
    sink(m.get().b.clone());
}

struct StString {
    a: String,
    b: String,
}

struct SlotString<T> {
    n: T,
}

impl<T> SlotString<T> {
    fn get(&self) -> &T {
        let _a = p("fixture.rs:48:8 get");
        &self.n
    }
}

fn wrap_string<T>(s: T) -> SlotString<T> {
    let _a = p("fixture.rs:54:4 wrap_string");
    SlotString { n: s }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:59:15 flow_string");
    let m = wrap_string(StString { a: source_string(), b: "c20".to_string() });
    sink_string(m.get().a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:65:15 ctrl_string");
    let m = wrap_string(StString { a: source_string(), b: "c20".to_string() });
    sink_string(m.get().b.clone());
}
