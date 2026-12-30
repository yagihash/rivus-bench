use crate::rt::{p, sink, sink_string, source, source_string};

// origin--hold-method: for each type a flow function and two controls, each of which differs from it in one line.

struct ObjInt {
    a: i64,
}

struct CInt<'a> {
    o: &'a mut ObjInt,
}

impl CInt<'_> {
    fn set(&mut self, v: i64) {
        let _a = p("fixture.rs:14:8 set");
        self.o.a = v;
    }
}

fn mk_int(o: &mut ObjInt) -> CInt<'_> {
    let _a = p("fixture.rs:20:4 mk_int");
    CInt { o }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let mut c = mk_int(&mut o);
    c.set(s);
    sink(o.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:36:15 ctrl_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let mut c = mk_int(&mut o);
    c.set(s);
    sink(o2.a.clone());
}

pub(crate) fn ctrl2_int() {
    let _a = p("fixture.rs:47:15 ctrl2_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let mut c = mk_int(&mut o);
    c.set(k);
    sink(o.a.clone());
}

struct ObjString {
    a: String,
}

struct CString<'a> {
    o: &'a mut ObjString,
}

impl CString<'_> {
    fn set(&mut self, v: String) {
        let _a = p("fixture.rs:67:8 set");
        self.o.a = v;
    }
}

fn mk_string(o: &mut ObjString) -> CString<'_> {
    let _a = p("fixture.rs:73:4 mk_string");
    CString { o }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:78:15 flow_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let mut c = mk_string(&mut o);
    c.set(s);
    sink_string(o.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:89:15 ctrl_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let mut c = mk_string(&mut o);
    c.set(s);
    sink_string(o2.a.clone());
}

pub(crate) fn ctrl2_string() {
    let _a = p("fixture.rs:100:15 ctrl2_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let mut c = mk_string(&mut o);
    c.set(k);
    sink_string(o.a.clone());
}
