use crate::rt::{p, sink, sink_string, source, source_string};

// combo--elem-alias-two: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let xs = vec![std::rc::Rc::new(std::cell::RefCell::new(ItmInt { a: 30, b: 20 })), std::rc::Rc::new(std::cell::RefCell::new(ItmInt { a: 30, b: 20 }))];
    let p = std::rc::Rc::clone(&xs[0]);
    let q = std::rc::Rc::clone(&xs[0]);
    p.borrow_mut().a = source();
    sink(q.borrow().a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let xs = vec![std::rc::Rc::new(std::cell::RefCell::new(ItmInt { a: 30, b: 20 })), std::rc::Rc::new(std::cell::RefCell::new(ItmInt { a: 30, b: 20 }))];
    let p = std::rc::Rc::clone(&xs[0]);
    let q = std::rc::Rc::clone(&xs[0]);
    p.borrow_mut().a = source();
    sink(q.borrow().b.clone());
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let xs = vec![std::rc::Rc::new(std::cell::RefCell::new(ItmString { a: "c30".to_string(), b: "c20".to_string() })), std::rc::Rc::new(std::cell::RefCell::new(ItmString { a: "c30".to_string(), b: "c20".to_string() }))];
    let p = std::rc::Rc::clone(&xs[0]);
    let q = std::rc::Rc::clone(&xs[0]);
    p.borrow_mut().a = source_string();
    sink_string(q.borrow().a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:42:15 ctrl_string");
    let xs = vec![std::rc::Rc::new(std::cell::RefCell::new(ItmString { a: "c30".to_string(), b: "c20".to_string() })), std::rc::Rc::new(std::cell::RefCell::new(ItmString { a: "c30".to_string(), b: "c20".to_string() }))];
    let p = std::rc::Rc::clone(&xs[0]);
    let q = std::rc::Rc::clone(&xs[0]);
    p.borrow_mut().a = source_string();
    sink_string(q.borrow().b.clone());
}
