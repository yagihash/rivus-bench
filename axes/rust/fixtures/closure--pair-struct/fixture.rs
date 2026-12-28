use crate::rt::{p, sink, sink_string, source, source_string};

// closure--pair-struct: for each type a flow function and its control, which differs from it in one line.

struct PairInt {
    set: Box<dyn Fn(i64)>,
    get: Box<dyn Fn() -> i64>,
}

fn mk_int() -> PairInt {
    let _a = p("fixture.rs:10:4 mk_int");
    let v = std::rc::Rc::new(std::cell::RefCell::new(<i64>::default()));
    let w = v.clone();
    let set = move |x: i64| {
        let _a = p("fixture.rs:14:20 closure");
        *w.borrow_mut() = x;
    };
    let get = move || {
        let _a = p("fixture.rs:18:20 closure");
        v.borrow().clone()
    };
    PairInt { set: Box::new(set), get: Box::new(get) }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let a = mk_int();
    let b = mk_int();
    (a.set)(source());
    (b.set)(20);
    sink((a.get)());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:34:15 ctrl_int");
    let a = mk_int();
    let b = mk_int();
    (a.set)(source());
    (b.set)(20);
    sink((b.get)());
}

struct PairString {
    set: Box<dyn Fn(String)>,
    get: Box<dyn Fn() -> String>,
}

fn mk_string() -> PairString {
    let _a = p("fixture.rs:48:4 mk_string");
    let v = std::rc::Rc::new(std::cell::RefCell::new(<String>::default()));
    let w = v.clone();
    let set = move |x: String| {
        let _a = p("fixture.rs:52:20 closure");
        *w.borrow_mut() = x;
    };
    let get = move || {
        let _a = p("fixture.rs:56:20 closure");
        v.borrow().clone()
    };
    PairString { set: Box::new(set), get: Box::new(get) }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:63:15 flow_string");
    let a = mk_string();
    let b = mk_string();
    (a.set)(source_string());
    (b.set)("c20".to_string());
    sink_string((a.get)());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:72:15 ctrl_string");
    let a = mk_string();
    let b = mk_string();
    (a.set)(source_string());
    (b.set)("c20".to_string());
    sink_string((b.get)());
}
