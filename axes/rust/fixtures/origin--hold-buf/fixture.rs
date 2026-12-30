use crate::rt::{p, sink, sink_string, source, source_string};

// origin--hold-buf: for each type a flow function and two controls, each of which differs from it in one line.

struct CInt<'a> {
    b: &'a mut String,
}

fn mk_int(b: &mut String) -> CInt<'_> {
    let _a = p("fixture.rs:9:4 mk_int");
    CInt { b }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let mut b = String::new();
    let b2 = 30.to_string();
    let s = source();
    let k = 20;
    let c = mk_int(&mut b);
    c.b.push_str(&s.to_string());
    sink(b.parse::<i64>().unwrap());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let mut b = String::new();
    let b2 = 30.to_string();
    let s = source();
    let k = 20;
    let c = mk_int(&mut b);
    c.b.push_str(&s.to_string());
    sink(b2.parse::<i64>().unwrap());
}

pub(crate) fn ctrl2_int() {
    let _a = p("fixture.rs:36:15 ctrl2_int");
    let mut b = String::new();
    let b2 = 30.to_string();
    let s = source();
    let k = 20;
    let c = mk_int(&mut b);
    c.b.push_str(&k.to_string());
    sink(b.parse::<i64>().unwrap());
}

struct CString<'a> {
    b: &'a mut String,
}

fn mk_string(b: &mut String) -> CString<'_> {
    let _a = p("fixture.rs:51:4 mk_string");
    CString { b }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:56:15 flow_string");
    let mut b = String::new();
    let b2 = "c30".to_string().to_string();
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut b);
    c.b.push_str(&s.to_string());
    sink_string(b);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:67:15 ctrl_string");
    let mut b = String::new();
    let b2 = "c30".to_string().to_string();
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut b);
    c.b.push_str(&s.to_string());
    sink_string(b2);
}

pub(crate) fn ctrl2_string() {
    let _a = p("fixture.rs:78:15 ctrl2_string");
    let mut b = String::new();
    let b2 = "c30".to_string().to_string();
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut b);
    c.b.push_str(&k.to_string());
    sink_string(b);
}
