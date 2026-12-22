use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-store-ret: for each type a flow function and its control, which differs from it in one line.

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

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:20:15 flow_int");
    let mut b = HolderInt { o: None };
    let mut c = HolderInt { o: None };
    let x = build_int(&mut b);
    let y = build_int(&mut c);
    let _ = (&x, &y);
    b.o.as_ref().unwrap().borrow_mut().val = source();
    sink(x.borrow().val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let mut b = HolderInt { o: None };
    let mut c = HolderInt { o: None };
    let x = build_int(&mut b);
    let y = build_int(&mut c);
    let _ = (&x, &y);
    b.o.as_ref().unwrap().borrow_mut().val = source();
    sink(y.borrow().val.clone());
}

struct ObjString {
    val: String,
}

struct HolderString {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjString>>>,
}

fn build_string(b: &mut HolderString) -> std::rc::Rc<std::cell::RefCell<ObjString>> {
    let _a = p("fixture.rs:50:4 build_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    b.o = Some(o.clone());
    o
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:57:15 flow_string");
    let mut b = HolderString { o: None };
    let mut c = HolderString { o: None };
    let x = build_string(&mut b);
    let y = build_string(&mut c);
    let _ = (&x, &y);
    b.o.as_ref().unwrap().borrow_mut().val = source_string();
    sink_string(x.borrow().val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:68:15 ctrl_string");
    let mut b = HolderString { o: None };
    let mut c = HolderString { o: None };
    let x = build_string(&mut b);
    let y = build_string(&mut c);
    let _ = (&x, &y);
    b.o.as_ref().unwrap().borrow_mut().val = source_string();
    sink_string(y.borrow().val.clone());
}
