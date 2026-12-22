use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-self-check: for each type a flow function and its control, which differs from it in one line.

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

fn check_int(o: &std::rc::Rc<std::cell::RefCell<ObjInt>>) {
    let _a = p("fixture.rs:21:4 check_int");
    sink(o.borrow().val.clone());
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:26:15 flow_int");
    let s = build_int();
    let t = build_int();
    let _ = &t;
    let f = s.borrow().f.clone().unwrap();
    f(source());
    check_int(&s);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:36:15 ctrl_int");
    let s = build_int();
    let t = build_int();
    let _ = &t;
    let f = s.borrow().f.clone().unwrap();
    f(source());
    check_int(&t);
}

struct ObjString {
    val: String,
    f: Option<std::rc::Rc<dyn Fn(String)>>,
}

fn build_string() -> std::rc::Rc<std::cell::RefCell<ObjString>> {
    let _a = p("fixture.rs:51:4 build_string");
    let s = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string(), f: None }));
    let w = std::rc::Rc::downgrade(&s);
    s.borrow_mut().f = Some(std::rc::Rc::new(move |x| {
        let _a = p("fixture.rs:55:51 closure");
        w.upgrade().unwrap().borrow_mut().val = x;
    }));
    s
}

fn check_string(o: &std::rc::Rc<std::cell::RefCell<ObjString>>) {
    let _a = p("fixture.rs:62:4 check_string");
    sink_string(o.borrow().val.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:67:15 flow_string");
    let s = build_string();
    let t = build_string();
    let _ = &t;
    let f = s.borrow().f.clone().unwrap();
    f(source_string());
    check_string(&s);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:77:15 ctrl_string");
    let s = build_string();
    let t = build_string();
    let _ = &t;
    let f = s.borrow().f.clone().unwrap();
    f(source_string());
    check_string(&t);
}
