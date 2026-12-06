use crate::rt::{p, t};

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

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    {
        // The locals of a block are dropped in the reverse order of their declaration.
        let x = D { id: 11 };
        let _b = D { id: 12 };
        let _c = D { id: 13 };
        t(2);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:35:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:41:8 acc");
        format!("{}{}", self, v)
    }
}
struct Gd<'a, T: Acc> {
    v: T,
    log: &'a std::cell::Cell<T>,
}

impl<T: Acc> Drop for Gd<'_, T> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:52:8 drop");
        let o = self.log.take();
        let n = o.acc(&self.v);
        self.log.set(n);
    }
}

pub fn flow_drop_first() {
    let _a = p("fixture.rs:60:8 flow_drop_first");
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: source(), log: &log };
        let _y = Gd { v: 20, log: &log };
    }
    let r = log.take();
    sink(r);
}

pub fn flow_drop_last() {
    let _a = p("fixture.rs:73:8 flow_drop_last");
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: 10, log: &log };
        let _y = Gd { v: source(), log: &log };
    }
    let r = log.take();
    sink(r);
}

pub fn flow_drop_first_string() {
    let _a = p("fixture.rs:86:8 flow_drop_first_string");
    let _k = "c30".to_string();
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: source_string(), log: &log };
        let _y = Gd { v: "c20".to_string(), log: &log };
    }
    let r = log.take();
    sink_string(r);
}

pub fn flow_drop_last_string() {
    let _a = p("fixture.rs:99:8 flow_drop_last_string");
    let _k = "c30".to_string();
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: "c10".to_string(), log: &log };
        let _y = Gd { v: source_string(), log: &log };
    }
    let r = log.take();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:112:8 ctrl_1");
    let _k = source();
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: 10, log: &log };
        let _y = Gd { v: 20, log: &log };
    }
    let r = log.take();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:125:8 ctrl_2");
    let _k = source_string();
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: "c10".to_string(), log: &log };
        let _y = Gd { v: "c20".to_string(), log: &log };
    }
    let r = log.take();
    sink_string(r);
}
