use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-closure: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

struct HolderInt {
    f: Option<Box<dyn Fn(i64)>>,
}

fn register_int(h: &mut HolderInt) -> std::rc::Rc<std::cell::RefCell<ObjInt>> {
    let _a = p("fixture.rs:13:4 register_int");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
    let c = o.clone();
    h.f = Some(Box::new(move |x| {
        let _a = p("fixture.rs:17:30 closure");
        c.borrow_mut().val = x;
    }));
    o
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:24:15 flow_int");
    let mut h = HolderInt { f: None };
    let mut k = HolderInt { f: None };
    let x = register_int(&mut h);
    let y = register_int(&mut k);
    let _ = (&x, &y);
    (h.f.as_ref().unwrap())(source());
    sink(x.borrow().val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:35:15 ctrl_int");
    let mut h = HolderInt { f: None };
    let mut k = HolderInt { f: None };
    let x = register_int(&mut h);
    let y = register_int(&mut k);
    let _ = (&x, &y);
    (h.f.as_ref().unwrap())(source());
    sink(y.borrow().val.clone());
}

struct ObjString {
    val: String,
}

struct HolderString {
    f: Option<Box<dyn Fn(String)>>,
}

fn register_string(h: &mut HolderString) -> std::rc::Rc<std::cell::RefCell<ObjString>> {
    let _a = p("fixture.rs:54:4 register_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    let c = o.clone();
    h.f = Some(Box::new(move |x| {
        let _a = p("fixture.rs:58:30 closure");
        c.borrow_mut().val = x;
    }));
    o
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:65:15 flow_string");
    let mut h = HolderString { f: None };
    let mut k = HolderString { f: None };
    let x = register_string(&mut h);
    let y = register_string(&mut k);
    let _ = (&x, &y);
    (h.f.as_ref().unwrap())(source_string());
    sink_string(x.borrow().val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:76:15 ctrl_string");
    let mut h = HolderString { f: None };
    let mut k = HolderString { f: None };
    let x = register_string(&mut h);
    let y = register_string(&mut k);
    let _ = (&x, &y);
    (h.f.as_ref().unwrap())(source_string());
    sink_string(y.borrow().val.clone());
}
