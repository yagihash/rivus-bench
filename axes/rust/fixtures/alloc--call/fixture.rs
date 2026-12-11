use crate::rt::{p, sink, sink_string, source, source_string};

// alloc--call: for each type a flow function and its control, which differs from it in one line.

struct SlotInt {
    v: i64,
}

fn new_slot_int(v: i64) -> Box<SlotInt> {
    let _a = p("fixture.rs:9:4 new_slot_int");
    Box::new(SlotInt { v })
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let a = new_slot_int(source());
    let b = new_slot_int(20);
    sink(a.v);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let a = new_slot_int(source());
    let b = new_slot_int(20);
    sink(b.v);
}

struct SlotString {
    v: String,
}

fn new_slot_string(v: String) -> Box<SlotString> {
    let _a = p("fixture.rs:32:4 new_slot_string");
    Box::new(SlotString { v })
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let a = new_slot_string(source_string());
    let b = new_slot_string("c20".to_string());
    sink_string(a.v);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    let a = new_slot_string(source_string());
    let b = new_slot_string("c20".to_string());
    sink_string(b.v);
}
