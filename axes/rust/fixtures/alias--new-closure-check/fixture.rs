use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-closure-check: for each type a flow function and its control, which differs from it in one line.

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

fn check_int(o: &std::rc::Rc<std::cell::RefCell<ObjInt>>) {
    let _a = p("fixture.rs:24:4 check_int");
    sink(o.borrow().val.clone());
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:29:15 flow_int");
    let mut h = HolderInt { f: None };
    let mut k = HolderInt { f: None };
    let x = register_int(&mut h);
    let y = register_int(&mut k);
    let _ = (&x, &y);
    (h.f.as_ref().unwrap())(source());
    check_int(&x);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:40:15 ctrl_int");
    let mut h = HolderInt { f: None };
    let mut k = HolderInt { f: None };
    let x = register_int(&mut h);
    let y = register_int(&mut k);
    let _ = (&x, &y);
    (h.f.as_ref().unwrap())(source());
    check_int(&y);
}

struct ObjString {
    val: String,
}

struct HolderString {
    f: Option<Box<dyn Fn(String)>>,
}

fn register_string(h: &mut HolderString) -> std::rc::Rc<std::cell::RefCell<ObjString>> {
    let _a = p("fixture.rs:59:4 register_string");
    let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
    let c = o.clone();
    h.f = Some(Box::new(move |x| {
        let _a = p("fixture.rs:63:30 closure");
        c.borrow_mut().val = x;
    }));
    o
}

fn check_string(o: &std::rc::Rc<std::cell::RefCell<ObjString>>) {
    let _a = p("fixture.rs:70:4 check_string");
    sink_string(o.borrow().val.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:75:15 flow_string");
    let mut h = HolderString { f: None };
    let mut k = HolderString { f: None };
    let x = register_string(&mut h);
    let y = register_string(&mut k);
    let _ = (&x, &y);
    (h.f.as_ref().unwrap())(source_string());
    check_string(&x);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:86:15 ctrl_string");
    let mut h = HolderString { f: None };
    let mut k = HolderString { f: None };
    let x = register_string(&mut h);
    let y = register_string(&mut k);
    let _ = (&x, &y);
    (h.f.as_ref().unwrap())(source_string());
    check_string(&y);
}
