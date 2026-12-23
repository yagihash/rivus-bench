use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-self-arg: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

fn each_int(a: i64, mut f: impl FnMut(i64)) {
    let _a = p("fixture.rs:10:4 each_int");
    f(a);
}

impl ObjInt {
    fn run(&mut self, a: i64) {
        let _a = p("fixture.rs:16:8 run");
        each_int(a, |x| {
            let _a = p("fixture.rs:18:21 closure");
            self.s = x;
        });
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    let mut q = ObjInt { s: 20, w: 30 };
    o.run(source());
    q.run(20);
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:34:15 ctrl_int");
    let mut o = ObjInt { s: 20, w: 30 };
    let mut q = ObjInt { s: 20, w: 30 };
    o.run(source());
    q.run(20);
    sink(q.s.clone());
}

struct ObjString {
    s: String,
    w: String,
}

fn each_string(a: String, mut f: impl FnMut(String)) {
    let _a = p("fixture.rs:48:4 each_string");
    f(a);
}

impl ObjString {
    fn run(&mut self, a: String) {
        let _a = p("fixture.rs:54:8 run");
        each_string(a, |x| {
            let _a = p("fixture.rs:56:24 closure");
            self.s = x;
        });
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:63:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    let mut q = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    o.run(source_string());
    q.run("c20".to_string());
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:72:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    let mut q = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    o.run(source_string());
    q.run("c20".to_string());
    sink_string(q.s.clone());
}
