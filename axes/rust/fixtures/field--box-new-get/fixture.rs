use crate::rt::{p, sink, sink_string, source, source_string};

// field--box-new-get: for each type a flow function and its control, which differs from it in one line.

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

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:21:15 flow_int");
    let m = SlotInt { n: StInt { a: source(), b: 20 } };
    let m2 = SlotInt { n: StInt { a: 20, b: 30 } };
    sink(m.get().a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:28:15 ctrl_int");
    let m = SlotInt { n: StInt { a: source(), b: 20 } };
    let m2 = SlotInt { n: StInt { a: 20, b: 30 } };
    sink(m2.get().a.clone());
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
        let _a = p("fixture.rs:45:8 get");
        &self.n
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:51:15 flow_string");
    let m = SlotString { n: StString { a: source_string(), b: "c20".to_string() } };
    let m2 = SlotString { n: StString { a: "c20".to_string(), b: "c30".to_string() } };
    sink_string(m.get().a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:58:15 ctrl_string");
    let m = SlotString { n: StString { a: source_string(), b: "c20".to_string() } };
    let m2 = SlotString { n: StString { a: "c20".to_string(), b: "c30".to_string() } };
    sink_string(m2.get().a.clone());
}
