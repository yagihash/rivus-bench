use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-obj-field: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

struct HolderInt<'a> {
    f: Box<dyn FnMut(i64) + 'a>,
}

fn run_int(o: &mut ObjInt, a: i64) {
    let _a = p("fixture.rs:14:4 run_int");
    let mut h = HolderInt {
        f: Box::new(|x| {
            let _a = p("fixture.rs:17:21 closure");
            o.s = x;
        }),
    };
    (h.f)(a);
}

fn keep_int(o: &mut ObjInt, a: i64) {
    let _a = p("fixture.rs:25:4 keep_int");
    let _h = HolderInt {
        f: Box::new(|x| {
            let _a = p("fixture.rs:28:21 closure");
            o.s = x;
        }),
    };
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:35:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    run_int(&mut o, source());
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:42:15 ctrl_int");
    let mut o = ObjInt { s: 20, w: 30 };
    keep_int(&mut o, source());
    sink(o.s.clone());
}

struct ObjString {
    s: String,
    w: String,
}

struct HolderString<'a> {
    f: Box<dyn FnMut(String) + 'a>,
}

fn run_string(o: &mut ObjString, a: String) {
    let _a = p("fixture.rs:58:4 run_string");
    let mut h = HolderString {
        f: Box::new(|x| {
            let _a = p("fixture.rs:61:21 closure");
            o.s = x;
        }),
    };
    (h.f)(a);
}

fn keep_string(o: &mut ObjString, a: String) {
    let _a = p("fixture.rs:69:4 keep_string");
    let _h = HolderString {
        f: Box::new(|x| {
            let _a = p("fixture.rs:72:21 closure");
            o.s = x;
        }),
    };
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:79:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    run_string(&mut o, source_string());
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:86:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    keep_string(&mut o, source_string());
    sink_string(o.s.clone());
}
