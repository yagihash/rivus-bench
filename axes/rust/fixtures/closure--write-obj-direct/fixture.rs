use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-obj-direct: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

fn run_int(o: &mut ObjInt, a: i64) {
    let _a = p("fixture.rs:10:4 run_int");
    let mut f = |x| {
        let _a = p("fixture.rs:12:17 closure");
        o.s = x;
    };
    f(a);
}

fn keep_int(o: &mut ObjInt, a: i64) {
    let _a = p("fixture.rs:19:4 keep_int");
    let _f = |x: i64| {
        let _a = p("fixture.rs:21:14 closure");
        o.s = x;
    };
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:27:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    run_int(&mut o, source());
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:34:15 ctrl_int");
    let mut o = ObjInt { s: 20, w: 30 };
    keep_int(&mut o, source());
    sink(o.s.clone());
}

struct ObjString {
    s: String,
    w: String,
}

fn run_string(o: &mut ObjString, a: String) {
    let _a = p("fixture.rs:46:4 run_string");
    let mut f = |x| {
        let _a = p("fixture.rs:48:17 closure");
        o.s = x;
    };
    f(a);
}

fn keep_string(o: &mut ObjString, a: String) {
    let _a = p("fixture.rs:55:4 keep_string");
    let _f = |x: String| {
        let _a = p("fixture.rs:57:14 closure");
        o.s = x;
    };
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:63:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    run_string(&mut o, source_string());
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:70:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    keep_string(&mut o, source_string());
    sink_string(o.s.clone());
}
