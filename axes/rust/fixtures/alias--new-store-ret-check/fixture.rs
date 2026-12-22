use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-store-ret-check: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

struct HolderInt {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjInt>>>,
}

fn build_int(b: &mut HolderInt) -> std::rc::Rc<std::cell::RefCell<ObjInt>> {
    let _a = p("fixture.rs:13:4 build_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    b.o = Some(o.clone());
    o
}

fn check_int(o: &std::rc::Rc<std::cell::RefCell<ObjInt>>) {
    let _a = p("fixture.rs:20:4 check_int");
    sink(o.borrow().val.clone());
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let mut b = HolderInt { o: None };
    let mut c = HolderInt { o: None };
    let x = build_int(&mut b);
    let y = build_int(&mut c);
    let _ = (&x, &y);
    b.o.as_ref().unwrap().borrow_mut().val = source();
    check_int(&x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:36:15 ctrl_int");
    let mut b = HolderInt { o: None };
    let mut c = HolderInt { o: None };
    let x = build_int(&mut b);
    let y = build_int(&mut c);
    let _ = (&x, &y);
    b.o.as_ref().unwrap().borrow_mut().val = source();
    check_int(&y);
}

struct ObjString {
    val: String,
}

struct HolderString {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjString>>>,
}

fn build_string(b: &mut HolderString) -> std::rc::Rc<std::cell::RefCell<ObjString>> {
    let _a = p("fixture.rs:55:4 build_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    b.o = Some(o.clone());
    o
}

fn check_string(o: &std::rc::Rc<std::cell::RefCell<ObjString>>) {
    let _a = p("fixture.rs:62:4 check_string");
    sink_string(o.borrow().val.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:67:15 flow_string");
    let mut b = HolderString { o: None };
    let mut c = HolderString { o: None };
    let x = build_string(&mut b);
    let y = build_string(&mut c);
    let _ = (&x, &y);
    b.o.as_ref().unwrap().borrow_mut().val = source_string();
    check_string(&x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:78:15 ctrl_string");
    let mut b = HolderString { o: None };
    let mut c = HolderString { o: None };
    let x = build_string(&mut b);
    let y = build_string(&mut c);
    let _ = (&x, &y);
    b.o.as_ref().unwrap().borrow_mut().val = source_string();
    check_string(&y);
}
