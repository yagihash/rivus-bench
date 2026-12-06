use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops. `get` borrows the value: a value that is made in the expression that calls it is a temporary.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

impl D {
    fn get(&self, ok: bool) -> Option<i32> {
        let _a = p("fixture.rs:17:8 get");
        if ok { Some(self.id) } else { None }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    // Edition 2024: the temporary of the scrutinee is dropped before the `else` branch (in 2021 it lived to the end of the whole `if let`).
    if let Some(_v) = (D { id: 11 }).get(d()) {
        t(2);
    } else {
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
        let _a = p("fixture.rs:45:8 drop");
        let v = self.v.clone();
        let mut g = self.log.borrow_mut();
        g.push(v);
    }
}

impl<T: Clone> Gd<'_, T> {
    fn fl_get(&self, ok: bool) -> Option<T> {
        let _a = p("fixture.rs:54:8 fl_get");
        let v = self.v.clone();
        if ok { Some(v) } else { None }
    }
}

pub fn flow_before_else() {
    let _a = p("fixture.rs:61:8 flow_before_else");
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = source();
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn flow_before_else_string() {
    let _a = p("fixture.rs:77:8 flow_before_else_string");
    let init: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: String = "c20".to_string();
    let a: String = source_string();
    let _k = Gd { v: b, log: &log };
    let r: String = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        "mark".to_string()
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:93:8 ctrl_1");
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = source();
    let a: i64 = 10;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:109:8 ctrl_2");
    let init: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: String = source_string();
    let a: String = "c10".to_string();
    let _k = Gd { v: b, log: &log };
    let r: String = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        "mark".to_string()
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(r);
}
