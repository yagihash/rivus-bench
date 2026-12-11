use crate::rt::{p, sink, sink_string, source, source_string};

// alloc--local: for each type a flow function and its control, which differs from it in one line.

struct SlotInt {
    v: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:9:15 flow_int");
    let mut a = Box::new(SlotInt { v: 30 });
    let mut b = Box::new(SlotInt { v: 30 });
    a.v = source();
    b.v = 20;
    sink(a.v);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    let mut a = Box::new(SlotInt { v: 30 });
    let mut b = Box::new(SlotInt { v: 30 });
    a.v = source();
    b.v = 20;
    sink(b.v);
}

struct SlotString {
    v: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    let mut a = Box::new(SlotString { v: "c30".to_string() });
    let mut b = Box::new(SlotString { v: "c30".to_string() });
    a.v = source_string();
    b.v = "c20".to_string();
    sink_string(a.v);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:40:15 ctrl_string");
    let mut a = Box::new(SlotString { v: "c30".to_string() });
    let mut b = Box::new(SlotString { v: "c30".to_string() });
    a.v = source_string();
    b.v = "c20".to_string();
    sink_string(b.v);
}
