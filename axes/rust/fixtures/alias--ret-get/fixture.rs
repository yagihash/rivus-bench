use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-get: for each type a flow function and its control, which differs from it in one line.

#[derive(Clone)]
struct ObjInt {
    val: i64,
}

struct HolderInt {
    o: ObjInt,
}

impl HolderInt {
    fn get(&mut self) -> &mut ObjInt {
        let _a = p("fixture.rs:15:8 get");
        &mut self.o
    }

    fn snapshot(&mut self) -> ObjInt {
        let _a = p("fixture.rs:20:8 snapshot");
        self.o.clone()
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:26:15 flow_int");
    let mut b = HolderInt { o: ObjInt { val: 20 } };
    let q = b.get();
    q.val = source();
    sink(b.o.val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:34:15 ctrl_int");
    let mut b = HolderInt { o: ObjInt { val: 20 } };
    let mut q = b.snapshot();
    q.val = source();
    sink(b.o.val.clone());
}

#[derive(Clone)]
struct ObjString {
    val: String,
}

struct HolderString {
    o: ObjString,
}

impl HolderString {
    fn get(&mut self) -> &mut ObjString {
        let _a = p("fixture.rs:52:8 get");
        &mut self.o
    }

    fn snapshot(&mut self) -> ObjString {
        let _a = p("fixture.rs:57:8 snapshot");
        self.o.clone()
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:63:15 flow_string");
    let mut b = HolderString { o: ObjString { val: "c20".to_string() } };
    let q = b.get();
    q.val = source_string();
    sink_string(b.o.val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:71:15 ctrl_string");
    let mut b = HolderString { o: ObjString { val: "c20".to_string() } };
    let mut q = b.snapshot();
    q.val = source_string();
    sink_string(b.o.val.clone());
}
