use crate::rt::{p, sink, sink_string, source, source_string};

// recv--local: for each type a flow function and its control, which differs from it in one line.

struct HolderInt {
    v: i64,
}

impl HolderInt {
    fn set(&mut self, v: i64) {
        let _a = p("fixture.rs:10:8 set");
        self.v = v;
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:16:15 flow_int");
    let mut a = HolderInt { v: 30 };
    let mut b = HolderInt { v: 30 };
    a.set(source());
    b.set(20);
    sink(a.v);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let mut a = HolderInt { v: 30 };
    let mut b = HolderInt { v: 30 };
    a.set(source());
    b.set(20);
    sink(b.v);
}

struct HolderString {
    v: String,
}

impl HolderString {
    fn set(&mut self, v: String) {
        let _a = p("fixture.rs:39:8 set");
        self.v = v;
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let mut a = HolderString { v: "c30".to_string() };
    let mut b = HolderString { v: "c30".to_string() };
    a.set(source_string());
    b.set("c20".to_string());
    sink_string(a.v);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:54:15 ctrl_string");
    let mut a = HolderString { v: "c30".to_string() };
    let mut b = HolderString { v: "c30".to_string() };
    a.set(source_string());
    b.set("c20".to_string());
    sink_string(b.v);
}
