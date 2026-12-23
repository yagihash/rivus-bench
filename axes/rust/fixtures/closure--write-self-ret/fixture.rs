use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-self-ret: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

impl ObjInt {
    fn setter(&mut self) -> impl FnMut(i64) + '_ {
        let _a = p("fixture.rs:11:8 setter");
        move |x| {
            let _a = p("fixture.rs:13:14 closure");
            self.s = x;
        }
    }

    fn run(&mut self, a: i64) {
        let _a = p("fixture.rs:19:8 run");
        let mut f = self.setter();
        f(a);
    }

    fn keep(&mut self, a: i64) {
        let _a = p("fixture.rs:25:8 keep");
        let _f = self.setter();
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:31:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    o.run(source());
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:38:15 ctrl_int");
    let mut o = ObjInt { s: 20, w: 30 };
    o.keep(source());
    sink(o.s.clone());
}

struct ObjString {
    s: String,
    w: String,
}

impl ObjString {
    fn setter(&mut self) -> impl FnMut(String) + '_ {
        let _a = p("fixture.rs:51:8 setter");
        move |x| {
            let _a = p("fixture.rs:53:14 closure");
            self.s = x;
        }
    }

    fn run(&mut self, a: String) {
        let _a = p("fixture.rs:59:8 run");
        let mut f = self.setter();
        f(a);
    }

    fn keep(&mut self, a: String) {
        let _a = p("fixture.rs:65:8 keep");
        let _f = self.setter();
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:71:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    o.run(source_string());
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:78:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    o.keep(source_string());
    sink_string(o.s.clone());
}
