use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-obj-list: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

fn run_int(o: &mut ObjInt, a: i64) {
    let _a = p("fixture.rs:10:4 run_int");
    let mut fs: Vec<Box<dyn FnMut(i64) + '_>> = vec![Box::new(|x| {
        let _a = p("fixture.rs:12:63 closure");
        o.s = x;
    })];
    fs[0](a);
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:19:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    let mut q = ObjInt { s: 20, w: 30 };
    run_int(&mut o, source());
    run_int(&mut q, 20);
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:28:15 ctrl_int");
    let mut o = ObjInt { s: 20, w: 30 };
    let mut q = ObjInt { s: 20, w: 30 };
    run_int(&mut o, source());
    run_int(&mut q, 20);
    sink(q.s.clone());
}

struct ObjString {
    s: String,
    w: String,
}

fn run_string(o: &mut ObjString, a: String) {
    let _a = p("fixture.rs:42:4 run_string");
    let mut fs: Vec<Box<dyn FnMut(String) + '_>> = vec![Box::new(|x| {
        let _a = p("fixture.rs:44:66 closure");
        o.s = x;
    })];
    fs[0](a);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:51:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    let mut q = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    run_string(&mut o, source_string());
    run_string(&mut q, "c20".to_string());
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:60:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    let mut q = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    run_string(&mut o, source_string());
    run_string(&mut q, "c20".to_string());
    sink_string(q.s.clone());
}
