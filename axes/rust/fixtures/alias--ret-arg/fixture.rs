use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-arg: for each type a flow function and its control, which differs from it in one line.

#[derive(Clone)]
struct ObjInt {
    val: i64,
}

fn pass_int(o: &mut ObjInt) -> &mut ObjInt {
    let _a = p("fixture.rs:10:4 pass_int");
    o
}

fn dup_int(o: &ObjInt) -> ObjInt {
    let _a = p("fixture.rs:15:4 dup_int");
    o.clone()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:20:15 flow_int");
    let mut o = ObjInt { val: 20 };
    let p = pass_int(&mut o);
    p.val = source();
    sink(o.val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:28:15 ctrl_int");
    let mut o = ObjInt { val: 20 };
    let mut p = dup_int(&mut o);
    p.val = source();
    sink(o.val.clone());
}

#[derive(Clone)]
struct ObjString {
    val: String,
}

fn pass_string(o: &mut ObjString) -> &mut ObjString {
    let _a = p("fixture.rs:41:4 pass_string");
    o
}

fn dup_string(o: &ObjString) -> ObjString {
    let _a = p("fixture.rs:46:4 dup_string");
    o.clone()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:51:15 flow_string");
    let mut o = ObjString { val: "c20".to_string() };
    let p = pass_string(&mut o);
    p.val = source_string();
    sink_string(o.val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:59:15 ctrl_string");
    let mut o = ObjString { val: "c20".to_string() };
    let mut p = dup_string(&mut o);
    p.val = source_string();
    sink_string(o.val.clone());
}
