use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops (the calls of `drop` are made by the compiler, at the end of the scope).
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
    (D { id: 11 }).get(d());
    t(2);
    let _r = (D { id: 12 })
        .get(true);
    t(3);
    let _s = (D { id: 13 }).get(false);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:41:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:47:8 acc");
        format!("{}{}", self, v)
    }
}
struct Gd<'a, T: Acc> {
    v: T,
    log: &'a std::cell::Cell<T>,
}

impl<T: Acc> Drop for Gd<'_, T> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:58:8 drop");
        let o = self.log.take();
        let n = o.acc(&self.v);
        self.log.set(n);
    }
}

pub fn flow_statement_end() {
    let _a = p("fixture.rs:66:8 flow_statement_end");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = source();
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_statement_end_string() {
    let _a = p("fixture.rs:78:8 flow_statement_end_string");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a: String = source_string();
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: "c20".to_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:90:8 ctrl_1");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: source(), log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:102:8 ctrl_2");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a: String = "c10".to_string();
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: source_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}
