use crate::rt::{p, sink, sink_string, source, source_string};

// alias--set-narrowed: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
    rest: i64,
}

fn mark_int<E: std::any::Any>(x: &mut E, v: i64) {
    let _a = p("fixture.rs:10:4 mark_int");
    if let Some(b) = (x as &mut dyn std::any::Any).downcast_mut::<ObjInt>() {
        b.val = v;
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let mut a = ObjInt { val: 20, rest: 30 };
    mark_int(&mut a, source());
    sink(a.val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let mut a = ObjInt { val: 20, rest: 30 };
    mark_int(&mut a, source());
    sink(a.rest.clone());
}

struct ObjString {
    val: String,
    rest: String,
}

fn mark_string<E: std::any::Any>(x: &mut E, v: String) {
    let _a = p("fixture.rs:36:4 mark_string");
    if let Some(b) = (x as &mut dyn std::any::Any).downcast_mut::<ObjString>() {
        b.val = v;
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let mut a = ObjString { val: "c20".to_string(), rest: "c30".to_string() };
    mark_string(&mut a, source_string());
    sink_string(a.val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:50:15 ctrl_string");
    let mut a = ObjString { val: "c20".to_string(), rest: "c30".to_string() };
    mark_string(&mut a, source_string());
    sink_string(a.rest.clone());
}
