use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`, as in `IfExpression#if-let-temporary`. The mark in `drop` is the one the value is made with,
// so the marks of the run give the order of the drops. `get` borrows the value: a value that is made in the expression that calls it is a temporary.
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
    // Edition 2024 changed the `if let` scrutinee and the tail expression of a block, not this one: the temporary of the scrutinee of a
    // `match` lives to the end of the whole `match`, so it is dropped after the arm has run (`IfExpression#if-let-temporary`: before the `else` branch).
    match (D { id: 11 }).get(d()) {
        Some(_v) => {
            t(2);
        }
        None => {
            t(3);
        }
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
        let _a = p("fixture.rs:49:8 drop");
        let v = self.v.clone();
        let mut g = self.log.borrow_mut();
        g.push(v);
    }
}

impl<T: Clone> Gd<'_, T> {
    fn fl_get(&self, ok: bool) -> Option<T> {
        let _a = p("fixture.rs:58:8 fl_get");
        let v = self.v.clone();
        if ok { Some(v) } else { None }
    }
}

pub fn flow_after_arm() {
    let _a = p("fixture.rs:65:8 flow_after_arm");
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = source();
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn flow_after_arm_string() {
    let _a = p("fixture.rs:86:8 flow_after_arm_string");
    let init: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: String = "c20".to_string();
    let a: String = source_string();
    let m: String = "mark".to_string();
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink_string(r);
    let _ = &k;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:107:8 ctrl_1");
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = source();
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:128:8 ctrl_2");
    let init: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: String = source_string();
    let a: String = "c10".to_string();
    let m: String = "mark".to_string();
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink_string(r);
    let _ = &k;
}
