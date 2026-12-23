use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-self-field: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

struct HolderInt<'a> {
    f: Box<dyn FnMut(i64) + 'a>,
}

impl ObjInt {
    fn run(&mut self, a: i64) {
        let _a = p("fixture.rs:15:8 run");
        let mut h = HolderInt {
            f: Box::new(|x| {
                let _a = p("fixture.rs:18:25 closure");
                self.s = x;
            }),
        };
        (h.f)(a);
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:27:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    let mut q = ObjInt { s: 20, w: 30 };
    o.run(source());
    q.run(20);
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:36:15 ctrl_int");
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

struct HolderString<'a> {
    f: Box<dyn FnMut(String) + 'a>,
}

impl ObjString {
    fn run(&mut self, a: String) {
        let _a = p("fixture.rs:55:8 run");
        let mut h = HolderString {
            f: Box::new(|x| {
                let _a = p("fixture.rs:58:25 closure");
                self.s = x;
            }),
        };
        (h.f)(a);
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:67:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    let mut q = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    o.run(source_string());
    q.run("c20".to_string());
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:76:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    let mut q = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    o.run(source_string());
    q.run("c20".to_string());
    sink_string(q.s.clone());
}
