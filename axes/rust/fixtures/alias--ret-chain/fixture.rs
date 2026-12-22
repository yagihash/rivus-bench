use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-chain: for each type a flow function and its control, which differs from it in one line.

#[derive(Clone)]
struct ObjInt {
    val: i64,
}

fn pass_int(o: &mut ObjInt) -> &mut ObjInt {
    let _a = p("fixture.rs:10:4 pass_int");
    o
}

fn pass2_int(o: &mut ObjInt) -> &mut ObjInt {
    let _a = p("fixture.rs:15:4 pass2_int");
    pass_int(o)
}

fn dup_int(o: &ObjInt) -> ObjInt {
    let _a = p("fixture.rs:20:4 dup_int");
    o.clone()
}

fn dup2_int(o: &ObjInt) -> ObjInt {
    let _a = p("fixture.rs:25:4 dup2_int");
    dup_int(o)
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:30:15 flow_int");
    let mut o = ObjInt { val: 20 };
    let p = pass2_int(&mut o);
    p.val = source();
    sink(o.val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:38:15 ctrl_int");
    let mut o = ObjInt { val: 20 };
    let mut p = dup2_int(&mut o);
    p.val = source();
    sink(o.val.clone());
}

#[derive(Clone)]
struct ObjString {
    val: String,
}

fn pass_string(o: &mut ObjString) -> &mut ObjString {
    let _a = p("fixture.rs:51:4 pass_string");
    o
}

fn pass2_string(o: &mut ObjString) -> &mut ObjString {
    let _a = p("fixture.rs:56:4 pass2_string");
    pass_string(o)
}

fn dup_string(o: &ObjString) -> ObjString {
    let _a = p("fixture.rs:61:4 dup_string");
    o.clone()
}

fn dup2_string(o: &ObjString) -> ObjString {
    let _a = p("fixture.rs:66:4 dup2_string");
    dup_string(o)
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:71:15 flow_string");
    let mut o = ObjString { val: "c20".to_string() };
    let p = pass2_string(&mut o);
    p.val = source_string();
    sink_string(o.val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:79:15 ctrl_string");
    let mut o = ObjString { val: "c20".to_string() };
    let mut p = dup2_string(&mut o);
    p.val = source_string();
    sink_string(o.val.clone());
}
