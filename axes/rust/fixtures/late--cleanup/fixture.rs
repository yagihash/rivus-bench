use crate::rt::{p, sink, sink_string, source, source_string};

// late--cleanup: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    a: std::cell::RefCell<i64>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:9:15 flow_int");
    let o = std::rc::Rc::new(ObjInt { a: std::cell::RefCell::new(20) });
    let q = std::rc::Rc::new(ObjInt { a: std::cell::RefCell::new(20) });
    let register = |b: std::rc::Rc<ObjInt>| {
        let _a = p("fixture.rs:13:20 closure");
        move || {
            let _a = p("fixture.rs:15:14 closure");
            sink(b.a.borrow().clone());
        }
    };
    let cleanup = register(o.clone());
    *o.a.borrow_mut() = source();
    cleanup();
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let o = std::rc::Rc::new(ObjInt { a: std::cell::RefCell::new(20) });
    let q = std::rc::Rc::new(ObjInt { a: std::cell::RefCell::new(20) });
    let register = |b: std::rc::Rc<ObjInt>| {
        let _a = p("fixture.rs:29:20 closure");
        move || {
            let _a = p("fixture.rs:31:14 closure");
            sink(b.a.borrow().clone());
        }
    };
    let cleanup = register(o.clone());
    *q.a.borrow_mut() = source();
    cleanup();
}

struct ObjString {
    a: std::cell::RefCell<String>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let o = std::rc::Rc::new(ObjString { a: std::cell::RefCell::new("c20".to_string()) });
    let q = std::rc::Rc::new(ObjString { a: std::cell::RefCell::new("c20".to_string()) });
    let register = |b: std::rc::Rc<ObjString>| {
        let _a = p("fixture.rs:49:20 closure");
        move || {
            let _a = p("fixture.rs:51:14 closure");
            sink_string(b.a.borrow().clone());
        }
    };
    let cleanup = register(o.clone());
    *o.a.borrow_mut() = source_string();
    cleanup();
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:61:15 ctrl_string");
    let o = std::rc::Rc::new(ObjString { a: std::cell::RefCell::new("c20".to_string()) });
    let q = std::rc::Rc::new(ObjString { a: std::cell::RefCell::new("c20".to_string()) });
    let register = |b: std::rc::Rc<ObjString>| {
        let _a = p("fixture.rs:65:20 closure");
        move || {
            let _a = p("fixture.rs:67:14 closure");
            sink_string(b.a.borrow().clone());
        }
    };
    let cleanup = register(o.clone());
    *q.a.borrow_mut() = source_string();
    cleanup();
}
