use crate::rt::{p, sink, sink_string, source, source_string};

// origin--hold-nested: for each type a flow function and two controls, each of which differs from it in one line.

struct ObjInt {
    a: i64,
}

struct CInt<'a> {
    o: &'a mut ObjInt,
}

fn mk_int(o: &mut ObjInt) -> CInt<'_> {
    let _a = p("fixture.rs:13:4 mk_int");
    CInt { o }
}

struct DInt<'a> {
    c: CInt<'a>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:22:15 flow_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let d = DInt { c: mk_int(&mut o) };
    d.c.o.a = s;
    sink(o.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:33:15 ctrl_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let d = DInt { c: mk_int(&mut o) };
    d.c.o.a = s;
    sink(o2.a.clone());
}

pub(crate) fn ctrl2_int() {
    let _a = p("fixture.rs:44:15 ctrl2_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let d = DInt { c: mk_int(&mut o) };
    d.c.o.a = k;
    sink(o.a.clone());
}

struct ObjString {
    a: String,
}

struct CString<'a> {
    o: &'a mut ObjString,
}

fn mk_string(o: &mut ObjString) -> CString<'_> {
    let _a = p("fixture.rs:63:4 mk_string");
    CString { o }
}

struct DString<'a> {
    c: CString<'a>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:72:15 flow_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let d = DString { c: mk_string(&mut o) };
    d.c.o.a = s;
    sink_string(o.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:83:15 ctrl_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let d = DString { c: mk_string(&mut o) };
    d.c.o.a = s;
    sink_string(o2.a.clone());
}

pub(crate) fn ctrl2_string() {
    let _a = p("fixture.rs:94:15 ctrl2_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let d = DString { c: mk_string(&mut o) };
    d.c.o.a = k;
    sink_string(o.a.clone());
}
