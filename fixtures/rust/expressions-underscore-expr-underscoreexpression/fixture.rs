use crate::rt::{p, t};

fn one() -> i32 {
    let _a = p("fixture.rs:3:4 one");
    t(5);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    // `_ = e;` evaluates e and drops the value; nothing is bound.
    _ = one();
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct Gd<'a, T: Clone> {
    v: T,
    log: &'a std::cell::RefCell<Vec<T>>,
}

impl<T: Clone> Drop for Gd<'_, T> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:27:8 drop");
        let v = self.v.clone();
        let mut l = self.log.borrow_mut();
        l.push(v);
    }
}

pub fn flow_destructure() {
    let _a = p("fixture.rs:35:8 flow_destructure");
    let a: i64 = source();
    let b: i64 = 20;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(if crate::rt::d() { x } else { first });
}

pub fn flow_drop_value() {
    let _a = p("fixture.rs:52:8 flow_drop_value");
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = source();
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(if crate::rt::d() { x } else { first });
}

pub fn flow_destructure_string() {
    let _a = p("fixture.rs:69:8 flow_destructure_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn flow_drop_value_string() {
    let _a = p("fixture.rs:86:8 flow_drop_value_string");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = source_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:103:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = source();
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:120:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}
