use crate::rt::{p, sink, sink_string, source, source_string};

// alias--set-check: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

struct HolderInt {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjInt>>>,
}

impl HolderInt {
    fn set(&mut self, o: std::rc::Rc<std::cell::RefCell<ObjInt>>) {
        let _a = p("fixture.rs:14:8 set");
        self.o = Some(o);
    }
}

fn check_int(o: &std::rc::Rc<std::cell::RefCell<ObjInt>>) {
    let _a = p("fixture.rs:20:4 check_int");
    sink(o.borrow().val.clone());
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 30 }));
    let _ = &p;
    let mut b = HolderInt { o: None };
    b.set(o.clone());
    b.o.as_ref().unwrap().borrow_mut().val = source();
    check_int(&o);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:36:15 ctrl_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 30 }));
    let _ = &p;
    let mut b = HolderInt { o: None };
    b.set(p.clone());
    b.o.as_ref().unwrap().borrow_mut().val = source();
    check_int(&o);
}

struct ObjString {
    val: String,
}

struct HolderString {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjString>>>,
}

impl HolderString {
    fn set(&mut self, o: std::rc::Rc<std::cell::RefCell<ObjString>>) {
        let _a = p("fixture.rs:56:8 set");
        self.o = Some(o);
    }
}

fn check_string(o: &std::rc::Rc<std::cell::RefCell<ObjString>>) {
    let _a = p("fixture.rs:62:4 check_string");
    sink_string(o.borrow().val.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:67:15 flow_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c30".to_string() }));
    let _ = &p;
    let mut b = HolderString { o: None };
    b.set(o.clone());
    b.o.as_ref().unwrap().borrow_mut().val = source_string();
    check_string(&o);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:78:15 ctrl_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c30".to_string() }));
    let _ = &p;
    let mut b = HolderString { o: None };
    b.set(p.clone());
    b.o.as_ref().unwrap().borrow_mut().val = source_string();
    check_string(&o);
}
