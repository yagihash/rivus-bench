use crate::rt::{p, sink, sink_string, source, source_string};

// recv--static: for each type a flow function and its control, which differs from it in one line.

struct HolderInt {
    v: i64,
}

impl HolderInt {
    fn get(&self) -> i64 {
        let _a = p("fixture.rs:10:8 get");
        self.v.clone()
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:16:15 flow_int");
    let a = HolderInt { v: source() };
    let b = HolderInt { v: 20 };
    sink(a.get());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let a = HolderInt { v: source() };
    let b = HolderInt { v: 20 };
    sink(b.get());
}

struct HolderString {
    v: String,
}

impl HolderString {
    fn get(&self) -> String {
        let _a = p("fixture.rs:35:8 get");
        self.v.clone()
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let a = HolderString { v: source_string() };
    let b = HolderString { v: "c20".to_string() };
    sink_string(a.get());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:48:15 ctrl_string");
    let a = HolderString { v: source_string() };
    let b = HolderString { v: "c20".to_string() };
    sink_string(b.get());
}
