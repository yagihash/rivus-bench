use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`: the mark in `drop` is the id of the value that is dropped.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

struct S {
    f: D,
}

fn consume(_v: D) {
    let _a = p("fixture.rs:19:4 consume");
    t(5);
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut a = D { id: 11 };
    t(a.id);
    // `=` drops the old value of the place, after the right operand was evaluated.
    a = D { id: 12 };
    t(a.id);
    let mut b = D { id: 13 };
    if d() {
        consume(b);
        t(2);
    }
    // The old value is dropped only if it was not moved away.
    b = D { id: 14 };
    t(b.id);
    let mut s = S { f: D { id: 15 } };
    s.f = D { id: 16 };
    t(s.f.id);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);

impl<T: Clone> Drop for OvD<'_, T> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:53:8 drop");
        let v = self.0.clone();
        let mut l = self.1.borrow_mut();
        l.push(v);
    }
}

pub fn flow_drop_old() {
    let _a = p("fixture.rs:61:8 flow_drop_old");
    let a: i64 = source();
    let b: i64 = 20;
    let _k = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_new() {
    let _a = p("fixture.rs:80:8 flow_drop_new");
    let a: i64 = 10;
    let b: i64 = source();
    let _k = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_old_string() {
    let _a = p("fixture.rs:99:8 flow_drop_old_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_new_string() {
    let _a = p("fixture.rs:118:8 flow_drop_new_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let _k = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:137:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = source();
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:156:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = source_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink_string(if crate::rt::d() { first } else { second });
}
