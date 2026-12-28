use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-self-once: for each type a flow function and its control, which differs from it in one line.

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
    let mut o = ObjInt { a: 20 };
    let mut p = ObjInt { a: 30 };
    let _ = &mut p;
    o.w(source());
    sink(o.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:26:15 ctrl_int");
    let mut o = ObjInt { a: 20 };
    let mut p = ObjInt { a: 30 };
    let _ = &mut p;
    p.w(source());
    sink(o.a.clone());
}

struct ObjString {
    a: String,
}

impl ObjString {
    fn w(&mut self, v: String) -> &mut ObjString {
        let _a = p("fixture.rs:40:8 w");
        self.a = v;
        self
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:47:15 flow_string");
    let mut o = ObjString { a: "c20".to_string() };
    let mut p = ObjString { a: "c30".to_string() };
    let _ = &mut p;
    o.w(source_string());
    sink_string(o.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:56:15 ctrl_string");
    let mut o = ObjString { a: "c20".to_string() };
    let mut p = ObjString { a: "c30".to_string() };
    let _ = &mut p;
    p.w(source_string());
    sink_string(o.a.clone());
}
