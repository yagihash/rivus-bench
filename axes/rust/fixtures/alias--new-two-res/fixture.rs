use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-two-res: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

fn twice_int() -> (std::rc::Rc<std::cell::RefCell<ObjInt>>, std::rc::Rc<std::cell::RefCell<ObjInt>>) {
    let _a = p("fixture.rs:9:4 twice_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    (o.clone(), o)
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let (a, b) = twice_int();
    let (c, d) = twice_int();
    let _ = (&b, &c, &d);
    a.borrow_mut().val = source();
    sink(b.borrow().val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let (a, b) = twice_int();
    let (c, d) = twice_int();
    let _ = (&b, &c, &d);
    a.borrow_mut().val = source();
    sink(d.borrow().val.clone());
}

struct ObjString {
    val: String,
}

fn twice_string() -> (std::rc::Rc<std::cell::RefCell<ObjString>>, std::rc::Rc<std::cell::RefCell<ObjString>>) {
    let _a = p("fixture.rs:37:4 twice_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    (o.clone(), o)
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let (a, b) = twice_string();
    let (c, d) = twice_string();
    let _ = (&b, &c, &d);
    a.borrow_mut().val = source_string();
    sink_string(b.borrow().val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:52:15 ctrl_string");
    let (a, b) = twice_string();
    let (c, d) = twice_string();
    let _ = (&b, &c, &d);
    a.borrow_mut().val = source_string();
    sink_string(d.borrow().val.clone());
}
