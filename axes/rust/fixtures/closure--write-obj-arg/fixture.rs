use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-obj-arg: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

fn each_int(a: i64, mut f: impl FnMut(i64)) {
    let _a = p("fixture.rs:10:4 each_int");
    f(a);
}

fn run_int(o: &mut ObjInt, a: i64) {
    let _a = p("fixture.rs:15:4 run_int");
    each_int(a, |x| {
        let _a = p("fixture.rs:17:17 closure");
        o.s = x;
    });
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:23:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    run_int(&mut o, source());
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:30:15 ctrl_int");
    let mut o = ObjInt { s: 20, w: 30 };
    run_int(&mut o, source());
    sink(o.w.clone());
}

struct ObjString {
    s: String,
    w: String,
}

fn each_string(a: String, mut f: impl FnMut(String)) {
    let _a = p("fixture.rs:42:4 each_string");
    f(a);
}

fn run_string(o: &mut ObjString, a: String) {
    let _a = p("fixture.rs:47:4 run_string");
    each_string(a, |x| {
        let _a = p("fixture.rs:49:20 closure");
        o.s = x;
    });
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:55:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    run_string(&mut o, source_string());
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:62:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    run_string(&mut o, source_string());
    sink_string(o.w.clone());
}
