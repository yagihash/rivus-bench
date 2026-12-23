use crate::rt::{p, sink, sink_string, source, source_string};

// alias--held-generic: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    v: i64,
}

struct TwoInt<E> {
    first: E,
    second: E,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let a = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { v: 20 }));
    let b = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { v: 30 }));
    let h = TwoInt { first: a.clone(), second: b.clone() };
    let _ = &h.second;
    h.first.borrow_mut().v = source();
    sink(a.borrow().v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let a = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { v: 20 }));
    let b = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { v: 30 }));
    let h = TwoInt { first: a.clone(), second: b.clone() };
    let _ = &h.second;
    h.first.borrow_mut().v = source();
    sink(b.borrow().v.clone());
}

struct ObjString {
    v: String,
}

struct TwoString<E> {
    first: E,
    second: E,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let a = std::rc::Rc::new(std::cell::RefCell::new(ObjString { v: "c20".to_string() }));
    let b = std::rc::Rc::new(std::cell::RefCell::new(ObjString { v: "c30".to_string() }));
    let h = TwoString { first: a.clone(), second: b.clone() };
    let _ = &h.second;
    h.first.borrow_mut().v = source_string();
    sink_string(a.borrow().v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:53:15 ctrl_string");
    let a = std::rc::Rc::new(std::cell::RefCell::new(ObjString { v: "c20".to_string() }));
    let b = std::rc::Rc::new(std::cell::RefCell::new(ObjString { v: "c30".to_string() }));
    let h = TwoString { first: a.clone(), second: b.clone() };
    let _ = &h.second;
    h.first.borrow_mut().v = source_string();
    sink_string(b.borrow().v.clone());
}
