use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-second: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    a: i64,
}

struct TwoInt {
    first: ObjInt,
    second: ObjInt,
}

impl TwoInt {
    fn pair(&mut self) -> (&mut ObjInt, &mut ObjInt) {
        let _a = p("fixture.rs:15:8 pair");
        (&mut self.first, &mut self.second)
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:21:15 flow_int");
    let mut t = TwoInt { first: ObjInt { a: 20 }, second: ObjInt { a: 30 } };
    let (_, p) = t.pair();
    p.a = source();
    sink(t.second.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:29:15 ctrl_int");
    let mut t = TwoInt { first: ObjInt { a: 20 }, second: ObjInt { a: 30 } };
    let (p, _) = t.pair();
    p.a = source();
    sink(t.second.a.clone());
}

struct ObjString {
    a: String,
}

struct TwoString {
    first: ObjString,
    second: ObjString,
}

impl TwoString {
    fn pair(&mut self) -> (&mut ObjString, &mut ObjString) {
        let _a = p("fixture.rs:47:8 pair");
        (&mut self.first, &mut self.second)
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:53:15 flow_string");
    let mut t = TwoString { first: ObjString { a: "c20".to_string() }, second: ObjString { a: "c30".to_string() } };
    let (_, p) = t.pair();
    p.a = source_string();
    sink_string(t.second.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:61:15 ctrl_string");
    let mut t = TwoString { first: ObjString { a: "c20".to_string() }, second: ObjString { a: "c30".to_string() } };
    let (p, _) = t.pair();
    p.a = source_string();
    sink_string(t.second.a.clone());
}
