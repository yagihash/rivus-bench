use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-self-direct: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

impl ObjInt {
    fn run(&mut self, a: i64) {
        let _a = p("fixture.rs:11:8 run");
        let mut f = |x| {
            let _a = p("fixture.rs:13:21 closure");
            self.s = x;
        };
        f(a);
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:21:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    o.run(source());
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:28:15 ctrl_int");
    let mut o = ObjInt { s: 20, w: 30 };
    o.run(source());
    sink(o.w.clone());
}

struct ObjString {
    s: String,
    w: String,
}

impl ObjString {
    fn run(&mut self, a: String) {
        let _a = p("fixture.rs:41:8 run");
        let mut f = |x| {
            let _a = p("fixture.rs:43:21 closure");
            self.s = x;
        };
        f(a);
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:51:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    o.run(source_string());
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:58:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    o.run(source_string());
    sink_string(o.w.clone());
}
