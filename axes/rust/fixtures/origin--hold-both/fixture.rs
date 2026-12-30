use crate::rt::{p, sink, sink_string, source, source_string};

// origin--hold-both: for each type a flow function and two controls, each of which differs from it in one line.

struct ObjInt {
    a: i64,
}

struct CInt {
    o: std::rc::Rc<std::cell::RefCell<ObjInt>>,
}

fn mk_int() -> (CInt, std::rc::Rc<std::cell::RefCell<ObjInt>>) {
    let _a = p("fixture.rs:13:4 mk_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { a: 30 }));
    (CInt { o: o.clone() }, o)
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:19:15 flow_int");
    let (c, o) = mk_int();
    let (c2, o2) = mk_int();
    let s = source();
    let k = 20;
    c.o.borrow_mut().a = s;
    sink(o.borrow().a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:29:15 ctrl_int");
    let (c, o) = mk_int();
    let (c2, o2) = mk_int();
    let s = source();
    let k = 20;
    c.o.borrow_mut().a = s;
    sink(o2.borrow().a.clone());
}

pub(crate) fn ctrl2_int() {
    let _a = p("fixture.rs:39:15 ctrl2_int");
    let (c, o) = mk_int();
    let (c2, o2) = mk_int();
    let s = source();
    let k = 20;
    c.o.borrow_mut().a = k;
    sink(o.borrow().a.clone());
}

struct ObjString {
    a: String,
}

struct CString {
    o: std::rc::Rc<std::cell::RefCell<ObjString>>,
}

fn mk_string() -> (CString, std::rc::Rc<std::cell::RefCell<ObjString>>) {
    let _a = p("fixture.rs:57:4 mk_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { a: "c30".to_string() }));
    (CString { o: o.clone() }, o)
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:63:15 flow_string");
    let (c, o) = mk_string();
    let (c2, o2) = mk_string();
    let s = source_string();
    let k = "c20".to_string();
    c.o.borrow_mut().a = s;
    sink_string(o.borrow().a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:73:15 ctrl_string");
    let (c, o) = mk_string();
    let (c2, o2) = mk_string();
    let s = source_string();
    let k = "c20".to_string();
    c.o.borrow_mut().a = s;
    sink_string(o2.borrow().a.clone());
}

pub(crate) fn ctrl2_string() {
    let _a = p("fixture.rs:83:15 ctrl2_string");
    let (c, o) = mk_string();
    let (c2, o2) = mk_string();
    let s = source_string();
    let k = "c20".to_string();
    c.o.borrow_mut().a = k;
    sink_string(o.borrow().a.clone());
}
