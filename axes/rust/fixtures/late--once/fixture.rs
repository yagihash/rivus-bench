use crate::rt::{p, sink, sink_string, source, source_string};

// late--once: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let s = std::cell::RefCell::new(20);
    let t = std::cell::RefCell::new(20);
    let f = std::cell::LazyCell::new(|| {
        let _a = p("fixture.rs:9:38 closure");
        sink(s.borrow().clone());
    });
    *s.borrow_mut() = source();
    std::cell::LazyCell::force(&f);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let s = std::cell::RefCell::new(20);
    let t = std::cell::RefCell::new(20);
    let f = std::cell::LazyCell::new(|| {
        let _a = p("fixture.rs:21:38 closure");
        sink(s.borrow().clone());
    });
    *t.borrow_mut() = source();
    std::cell::LazyCell::force(&f);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:29:15 flow_string");
    let s = std::cell::RefCell::new("c20".to_string());
    let t = std::cell::RefCell::new("c20".to_string());
    let f = std::cell::LazyCell::new(|| {
        let _a = p("fixture.rs:33:38 closure");
        sink_string(s.borrow().clone());
    });
    *s.borrow_mut() = source_string();
    std::cell::LazyCell::force(&f);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:41:15 ctrl_string");
    let s = std::cell::RefCell::new("c20".to_string());
    let t = std::cell::RefCell::new("c20".to_string());
    let f = std::cell::LazyCell::new(|| {
        let _a = p("fixture.rs:45:38 closure");
        sink_string(s.borrow().clone());
    });
    *t.borrow_mut() = source_string();
    std::cell::LazyCell::force(&f);
}
