use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-self: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
    f: Option<std::rc::Rc<dyn Fn(i64)>>,
}

fn build_int() -> std::rc::Rc<std::cell::RefCell<ObjInt>> {
    let _a = p("fixture.rs:10:4 build_int");
    let s = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20, f: None }));
    let w = std::rc::Rc::downgrade(&s);
    s.borrow_mut().f = Some(std::rc::Rc::new(move |x| {
        let _a = p("fixture.rs:14:51 closure");
        w.upgrade().unwrap().borrow_mut().val = x;
    }));
    s
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:21:15 flow_int");
    let s = build_int();
    let t = build_int();
    let _ = &t;
    let f = s.borrow().f.clone().unwrap();
    f(source());
    sink(s.borrow().val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let s = build_int();
    let t = build_int();
    let _ = &t;
    let f = s.borrow().f.clone().unwrap();
    f(source());
    sink(t.borrow().val.clone());
}

struct ObjString {
    val: String,
    f: Option<std::rc::Rc<dyn Fn(String)>>,
}

fn build_string() -> std::rc::Rc<std::cell::RefCell<ObjString>> {
    let _a = p("fixture.rs:46:4 build_string");
    let s = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string(), f: None }));
    let w = std::rc::Rc::downgrade(&s);
    s.borrow_mut().f = Some(std::rc::Rc::new(move |x| {
        let _a = p("fixture.rs:50:51 closure");
        w.upgrade().unwrap().borrow_mut().val = x;
    }));
    s
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:57:15 flow_string");
    let s = build_string();
    let t = build_string();
    let _ = &t;
    let f = s.borrow().f.clone().unwrap();
    f(source_string());
    sink_string(s.borrow().val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:67:15 ctrl_string");
    let s = build_string();
    let t = build_string();
    let _ = &t;
    let f = s.borrow().f.clone().unwrap();
    f(source_string());
    sink_string(t.borrow().val.clone());
}
