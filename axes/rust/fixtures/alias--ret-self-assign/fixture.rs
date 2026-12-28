use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-self-assign: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    a: i64,
}

impl ObjInt {
    fn w(&mut self, v: i64) -> &mut ObjInt {
        let _a = p("fixture.rs:10:8 w");
        self.a = v;
        self
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let mut o = ObjInt { a: 30 };
    let r = o.w(20).w(source());
    sink(r.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let mut o = ObjInt { a: 30 };
    let r = o.w(source()).w(20);
    sink(r.a.clone());
}

struct ObjString {
    a: String,
}

impl ObjString {
    fn w(&mut self, v: String) -> &mut ObjString {
        let _a = p("fixture.rs:36:8 w");
        self.a = v;
        self
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let mut o = ObjString { a: "c30".to_string() };
    let r = o.w("c20".to_string()).w(source_string());
    sink_string(r.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:50:15 ctrl_string");
    let mut o = ObjString { a: "c30".to_string() };
    let r = o.w(source_string()).w("c20".to_string());
    sink_string(r.a.clone());
}
