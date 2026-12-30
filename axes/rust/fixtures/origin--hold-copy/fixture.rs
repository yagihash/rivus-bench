use crate::rt::{p, sink, sink_string, source, source_string};

// origin--hold-copy: for each type a flow function and two controls, each of which differs from it in one line.

struct ObjInt {
    a: i64,
}

struct CInt {
    o: ObjInt,
}

fn mkc_int(o: &ObjInt) -> CInt {
    let _a = p("fixture.rs:13:4 mkc_int");
    CInt {
        o: ObjInt { a: o.a.clone() },
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:20:15 flow_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let mut c = mkc_int(&o);
    c.o.a = s;
    sink(c.o.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let mut c = mkc_int(&o);
    c.o.a = s;
    sink(o.a.clone());
}

pub(crate) fn ctrl2_int() {
    let _a = p("fixture.rs:42:15 ctrl2_int");
    let mut o = ObjInt { a: 30 };
    let o2 = ObjInt { a: 30 };
    let s = source();
    let k = 20;
    let mut c = mkc_int(&o);
    c.o.a = k;
    sink(c.o.a.clone());
}

struct ObjString {
    a: String,
}

struct CString {
    o: ObjString,
}

fn mkc_string(o: &ObjString) -> CString {
    let _a = p("fixture.rs:61:4 mkc_string");
    CString {
        o: ObjString { a: o.a.clone() },
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:68:15 flow_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let mut c = mkc_string(&o);
    c.o.a = s;
    sink_string(c.o.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:79:15 ctrl_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let mut c = mkc_string(&o);
    c.o.a = s;
    sink_string(o.a.clone());
}

pub(crate) fn ctrl2_string() {
    let _a = p("fixture.rs:90:15 ctrl2_string");
    let mut o = ObjString { a: "c30".to_string() };
    let o2 = ObjString { a: "c30".to_string() };
    let s = source_string();
    let k = "c20".to_string();
    let mut c = mkc_string(&o);
    c.o.a = k;
    sink_string(c.o.a.clone());
}
