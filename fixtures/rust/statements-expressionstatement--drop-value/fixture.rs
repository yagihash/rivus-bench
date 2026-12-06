use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

fn make(id: i32) -> D {
    let _a = p("fixture.rs:15:4 make");
    D { id }
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    // With `;` the value of the expression is dropped at the end of the statement.
    make(11);
    t(2);
    if d() {
        make(12);
        t(3);
    }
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
        let _a = p("fixture.rs:43:8 drop");
        let v = self.v.clone();
        let mut l = self.log.borrow_mut();
        l.push(v);
    }
}

pub fn flow_drop_value() {
    let _a = p("fixture.rs:51:8 flow_drop_value");
    let a: i64 = source();
    let b: i64 = 20;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn flow_drop_value_string() {
    let _a = p("fixture.rs:67:8 flow_drop_value_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:83:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = source();
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:99:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}
