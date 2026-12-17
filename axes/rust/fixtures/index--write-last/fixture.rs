use crate::rt::{p, sink, sink_string, source, source_string};

// index--write-last: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

fn put_int(e: &mut ItmInt, v: i64) {
    let _a = p("fixture.rs:10:4 put_int");
    e.a = v;
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }];
    put_int(xs.last_mut().unwrap(), source());
    sink(xs[2].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }];
    put_int(xs.last_mut().unwrap(), source());
    sink(xs[0].a.clone());
}

struct ItmString {
    a: String,
    b: String,
}

fn put_string(e: &mut ItmString, v: String) {
    let _a = p("fixture.rs:34:4 put_string");
    e.a = v;
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    put_string(xs.last_mut().unwrap(), source_string());
    sink_string(xs[2].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:46:15 ctrl_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    put_string(xs.last_mut().unwrap(), source_string());
    sink_string(xs[0].a.clone());
}
