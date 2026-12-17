use crate::rt::{p, sink, sink_string, source, source_string};

// index--write-method: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

impl ItmInt {
    fn set(&mut self, v: i64) {
        let _a = p("fixture.rs:11:8 set");
        self.a = v;
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }];
    xs[0].set(source());
    sink(xs[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let mut xs = vec![ItmInt { a: 30, b: 20 }, ItmInt { a: 30, b: 20 }];
    xs[0].set(source());
    sink(xs[1].a.clone());
}

struct ItmString {
    a: String,
    b: String,
}

impl ItmString {
    fn set(&mut self, v: String) {
        let _a = p("fixture.rs:37:8 set");
        self.a = v;
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    xs[0].set(source_string());
    sink_string(xs[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:50:15 ctrl_string");
    let mut xs = vec![ItmString { a: "c30".to_string(), b: "c20".to_string() }, ItmString { a: "c30".to_string(), b: "c20".to_string() }];
    xs[0].set(source_string());
    sink_string(xs[1].a.clone());
}
