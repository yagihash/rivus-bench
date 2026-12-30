use crate::rt::{p, sink, sink_string, source, source_string};

// origin--hold-plain: for each type a flow function and two controls, each of which differs from it in one line.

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

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let c = mk_int(&mut o);
    c.o.a = s;
    sink(o.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:29:15 ctrl_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let c = mk_int(&mut o);
    c.o.a = s;
    sink(o2.a.clone());
}

pub(crate) fn ctrl2_int() {
    let _a = p("fixture.rs:40:15 ctrl2_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let c = mk_int(&mut o);
    c.o.a = k;
    sink(o.a.clone());
}

struct ObjString {
    a: String,
}

struct CString<'a> {
    o: &'a mut ObjString,
}

fn mk_string(o: &mut ObjString) -> CString<'_> {
    let _a = p("fixture.rs:59:4 mk_string");
    CString { o }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:64:15 flow_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut o);
    c.o.a = s;
    sink_string(o.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:75:15 ctrl_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut o);
    c.o.a = s;
    sink_string(o2.a.clone());
}

pub(crate) fn ctrl2_string() {
    let _a = p("fixture.rs:86:15 ctrl2_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut o);
    c.o.a = k;
    sink_string(o.a.clone());
}
