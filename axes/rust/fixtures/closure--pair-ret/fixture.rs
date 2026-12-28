use crate::rt::{p, sink, sink_string, source, source_string};

// closure--pair-ret: for each type a flow function and its control, which differs from it in one line.

fn mk_int() -> (impl Fn(i64), impl Fn() -> i64) {
    let _a = p("fixture.rs:5:4 mk_int");
    let v = std::rc::Rc::new(std::cell::RefCell::new(<i64>::default()));
    let w = v.clone();
    let set = move |x: i64| {
        let _a = p("fixture.rs:9:20 closure");
        *w.borrow_mut() = x;
    };
    let get = move || {
        let _a = p("fixture.rs:13:20 closure");
        v.borrow().clone()
    };
    (set, get)
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:20:15 flow_int");
    let a = mk_int();
    let b = mk_int();
    let set = a.0;
    let get = a.1;
    let set2 = b.0;
    let get2 = b.1;
    set(source());
    set2(20);
    sink(get());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:33:15 ctrl_int");
    let a = mk_int();
    let b = mk_int();
    let set = a.0;
    let get = a.1;
    let set2 = b.0;
    let get2 = b.1;
    set(source());
    set2(20);
    sink(get2());
}

fn mk_string() -> (impl Fn(String), impl Fn() -> String) {
    let _a = p("fixture.rs:46:4 mk_string");
    let v = std::rc::Rc::new(std::cell::RefCell::new(<String>::default()));
    let w = v.clone();
    let set = move |x: String| {
        let _a = p("fixture.rs:50:20 closure");
        *w.borrow_mut() = x;
    };
    let get = move || {
        let _a = p("fixture.rs:54:20 closure");
        v.borrow().clone()
    };
    (set, get)
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:61:15 flow_string");
    let a = mk_string();
    let b = mk_string();
    let set = a.0;
    let get = a.1;
    let set2 = b.0;
    let get2 = b.1;
    set(source_string());
    set2("c20".to_string());
    sink_string(get());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:74:15 ctrl_string");
    let a = mk_string();
    let b = mk_string();
    let set = a.0;
    let get = a.1;
    let set2 = b.0;
    let get2 = b.1;
    set(source_string());
    set2("c20".to_string());
    sink_string(get2());
}
