use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-two-args: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

struct HolderInt {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjInt>>>,
}

fn link_int(a: &mut HolderInt, b: &mut HolderInt) {
    let _a = p("fixture.rs:13:4 link_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    a.o = Some(o.clone());
    b.o = Some(o);
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:20:15 flow_int");
    let mut a = HolderInt { o: None };
    let mut b = HolderInt { o: None };
    let mut c = HolderInt { o: None };
    let mut d = HolderInt { o: None };
    link_int(&mut a, &mut b);
    link_int(&mut c, &mut d);
    a.o.as_ref().unwrap().borrow_mut().val = source();
    sink(b.o.as_ref().unwrap().borrow().val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    let mut a = HolderInt { o: None };
    let mut b = HolderInt { o: None };
    let mut c = HolderInt { o: None };
    let mut d = HolderInt { o: None };
    link_int(&mut a, &mut b);
    link_int(&mut c, &mut d);
    a.o.as_ref().unwrap().borrow_mut().val = source();
    sink(d.o.as_ref().unwrap().borrow().val.clone());
}

struct ObjString {
    val: String,
}

struct HolderString {
    o: Option<std::rc::Rc<std::cell::RefCell<ObjString>>>,
}

fn link_string(a: &mut HolderString, b: &mut HolderString) {
    let _a = p("fixture.rs:52:4 link_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    a.o = Some(o.clone());
    b.o = Some(o);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:59:15 flow_string");
    let mut a = HolderString { o: None };
    let mut b = HolderString { o: None };
    let mut c = HolderString { o: None };
    let mut d = HolderString { o: None };
    link_string(&mut a, &mut b);
    link_string(&mut c, &mut d);
    a.o.as_ref().unwrap().borrow_mut().val = source_string();
    sink_string(b.o.as_ref().unwrap().borrow().val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:71:15 ctrl_string");
    let mut a = HolderString { o: None };
    let mut b = HolderString { o: None };
    let mut c = HolderString { o: None };
    let mut d = HolderString { o: None };
    link_string(&mut a, &mut b);
    link_string(&mut c, &mut d);
    a.o.as_ref().unwrap().borrow_mut().val = source_string();
    sink_string(d.o.as_ref().unwrap().borrow().val.clone());
}
