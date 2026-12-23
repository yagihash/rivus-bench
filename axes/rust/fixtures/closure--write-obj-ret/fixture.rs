use crate::rt::{p, sink, sink_string, source, source_string};

// closure--write-obj-ret: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    s: i64,
    w: i64,
}

fn setter_int(o: &mut ObjInt) -> impl FnMut(i64) + '_ {
    let _a = p("fixture.rs:10:4 setter_int");
    move |x| {
        let _a = p("fixture.rs:12:10 closure");
        o.s = x;
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let mut o = ObjInt { s: 20, w: 30 };
    let mut q = ObjInt { s: 20, w: 30 };
    {
        let mut f = setter_int(&mut o);
        let mut g = setter_int(&mut q);
        f(source());
        g(20);
    }
    sink(o.s.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let mut o = ObjInt { s: 20, w: 30 };
    let mut q = ObjInt { s: 20, w: 30 };
    {
        let mut f = setter_int(&mut o);
        let mut g = setter_int(&mut q);
        f(source());
        g(20);
    }
    sink(q.s.clone());
}

struct ObjString {
    s: String,
    w: String,
}

fn setter_string(o: &mut ObjString) -> impl FnMut(String) + '_ {
    let _a = p("fixture.rs:49:4 setter_string");
    move |x| {
        let _a = p("fixture.rs:51:10 closure");
        o.s = x;
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:57:15 flow_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    let mut q = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    {
        let mut f = setter_string(&mut o);
        let mut g = setter_string(&mut q);
        f(source_string());
        g("c20".to_string());
    }
    sink_string(o.s.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:70:15 ctrl_string");
    let mut o = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    let mut q = ObjString { s: "c20".to_string(), w: "c30".to_string() };
    {
        let mut f = setter_string(&mut o);
        let mut g = setter_string(&mut q);
        f(source_string());
        g("c20".to_string());
    }
    sink_string(q.s.clone());
}
