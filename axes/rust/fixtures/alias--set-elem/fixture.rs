use crate::rt::{p, sink, sink_string, source, source_string};

// alias--set-elem: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

struct HolderInt {
    os: Vec<std::rc::Rc<std::cell::RefCell<ObjInt>>>,
}

impl HolderInt {
    fn add(&mut self, o: std::rc::Rc<std::cell::RefCell<ObjInt>>) {
        let _a = p("fixture.rs:14:8 add");
        self.os.push(o);
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:20:15 flow_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 30 }));
    let _ = &p;
    let mut b = HolderInt { os: Vec::new() };
    b.add(o.clone());
    b.os[0].borrow_mut().val = source();
    sink(o.borrow().val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 30 }));
    let _ = &p;
    let mut b = HolderInt { os: Vec::new() };
    b.add(p.clone());
    b.os[0].borrow_mut().val = source();
    sink(o.borrow().val.clone());
}

struct ObjString {
    val: String,
}

struct HolderString {
    os: Vec<std::rc::Rc<std::cell::RefCell<ObjString>>>,
}

impl HolderString {
    fn add(&mut self, o: std::rc::Rc<std::cell::RefCell<ObjString>>) {
        let _a = p("fixture.rs:51:8 add");
        self.os.push(o);
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:57:15 flow_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c30".to_string() }));
    let _ = &p;
    let mut b = HolderString { os: Vec::new() };
    b.add(o.clone());
    b.os[0].borrow_mut().val = source_string();
    sink_string(o.borrow().val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:68:15 ctrl_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c30".to_string() }));
    let _ = &p;
    let mut b = HolderString { os: Vec::new() };
    b.add(p.clone());
    b.os[0].borrow_mut().val = source_string();
    sink_string(o.borrow().val.clone());
}
