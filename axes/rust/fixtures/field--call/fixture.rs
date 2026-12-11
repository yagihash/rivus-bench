use crate::rt::{p, sink, sink_string, source, source_string};

// field--call: for each type a flow function and its control, which differs from it in one line.

struct BoxInt {
    a: i64,
    b: i64,
}

fn store_int(o: &mut BoxInt, v: i64) {
    let _a = p("fixture.rs:10:4 store_int");
    o.a = v;
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let mut o = BoxInt { a: 20, b: 30 };
    store_int(&mut o, source());
    sink(o.a);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    let mut o = BoxInt { a: 20, b: 30 };
    store_int(&mut o, source());
    sink(o.b);
}

struct BoxString {
    a: String,
    b: String,
}

fn store_string(o: &mut BoxString, v: String) {
    let _a = p("fixture.rs:34:4 store_string");
    o.a = v;
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let mut o = BoxString { a: "c20".to_string(), b: "c30".to_string() };
    store_string(&mut o, source_string());
    sink_string(o.a);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:46:15 ctrl_string");
    let mut o = BoxString { a: "c20".to_string(), b: "c30".to_string() };
    store_string(&mut o, source_string());
    sink_string(o.b);
}
