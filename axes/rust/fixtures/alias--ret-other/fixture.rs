use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-other: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

fn pass_int(o: &mut ObjInt) -> &mut ObjInt {
    let _a = p("fixture.rs:9:4 pass_int");
    o
}

fn other_int(o: &ObjInt) -> ObjInt {
    let _a = p("fixture.rs:14:4 other_int");
    ObjInt { val: o.val.clone() }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:19:15 flow_int");
    let mut o = ObjInt { val: 20 };
    let p = pass_int(&mut o);
    p.val = source();
    sink(o.val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:27:15 ctrl_int");
    let mut o = ObjInt { val: 20 };
    let mut p = other_int(&mut o);
    p.val = source();
    sink(o.val.clone());
}

struct ObjString {
    val: String,
}

fn pass_string(o: &mut ObjString) -> &mut ObjString {
    let _a = p("fixture.rs:39:4 pass_string");
    o
}

fn other_string(o: &ObjString) -> ObjString {
    let _a = p("fixture.rs:44:4 other_string");
    ObjString { val: o.val.clone() }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:49:15 flow_string");
    let mut o = ObjString { val: "c20".to_string() };
    let p = pass_string(&mut o);
    p.val = source_string();
    sink_string(o.val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:57:15 ctrl_string");
    let mut o = ObjString { val: "c20".to_string() };
    let mut p = other_string(&mut o);
    p.val = source_string();
    sink_string(o.val.clone());
}
