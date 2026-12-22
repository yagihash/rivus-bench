use crate::rt::{p, sink, sink_string, source, source_string};

// alias--set-nested: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

struct InnerInt {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjInt>>>,
}

struct HolderInt {
    inner: InnerInt,
}

impl HolderInt {
    fn set(&mut self, o: std::rc::Rc<std::cell::RefCell<ObjInt>>) {
        let _a = p("fixture.rs:18:8 set");
        self.inner.o = Some(o);
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:24:15 flow_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 30 }));
    let _ = &p;
    let mut b = HolderInt { inner: InnerInt { o: None } };
    b.set(o.clone());
    b.inner.o.as_ref().unwrap().borrow_mut().val = source();
    sink(o.borrow().val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:35:15 ctrl_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 30 }));
    let _ = &p;
    let mut b = HolderInt { inner: InnerInt { o: None } };
    b.set(p.clone());
    b.inner.o.as_ref().unwrap().borrow_mut().val = source();
    sink(o.borrow().val.clone());
}

struct ObjString {
    val: String,
}

struct InnerString {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjString>>>,
}

struct HolderString {
    inner: InnerString,
}

impl HolderString {
    fn set(&mut self, o: std::rc::Rc<std::cell::RefCell<ObjString>>) {
        let _a = p("fixture.rs:59:8 set");
        self.inner.o = Some(o);
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:65:15 flow_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c30".to_string() }));
    let _ = &p;
    let mut b = HolderString { inner: InnerString { o: None } };
    b.set(o.clone());
    b.inner.o.as_ref().unwrap().borrow_mut().val = source_string();
    sink_string(o.borrow().val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:76:15 ctrl_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    let p = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c30".to_string() }));
    let _ = &p;
    let mut b = HolderString { inner: InnerString { o: None } };
    b.set(p.clone());
    b.inner.o.as_ref().unwrap().borrow_mut().val = source_string();
    sink_string(o.borrow().val.clone());
}
