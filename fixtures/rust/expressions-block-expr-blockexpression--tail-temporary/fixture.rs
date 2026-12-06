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

// Edition 2024: the temporary of the tail expression is dropped before the locals of the block (in 2021 after them).
fn tail() -> Option<i32> {
    let _a = p("fixture.rs:24:4 tail");
    t(5);
    let _l = D { id: 12 };
    (D { id: 11 }).get(d())
}

pub fn fixture() {
    let _a = p("fixture.rs:31:8 fixture");
    t(1);
    tail();
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:44:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:50:8 acc");
        format!("{}{}", self, v)
    }
}
struct Gd<'a, T: Acc> {
    v: T,
    log: &'a std::cell::Cell<T>,
}

impl<T: Acc> Drop for Gd<'_, T> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:61:8 drop");
        let o = self.log.take();
        let n = o.acc(&self.v);
        self.log.set(n);
    }
}

pub fn flow_tail_temporary() {
    let _a = p("fixture.rs:69:8 flow_tail_temporary");
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = source();
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    sink(r);
}

pub fn flow_local() {
    let _a = p("fixture.rs:84:8 flow_local");
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let b: i64 = source();
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    sink(r);
}

pub fn flow_tail_temporary_string() {
    let _a = p("fixture.rs:99:8 flow_tail_temporary_string");
    let _k = "c30".to_string();
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a: String = source_string();
    let b: String = "c20".to_string();
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    sink_string(r);
}

pub fn flow_local_string() {
    let _a = p("fixture.rs:114:8 flow_local_string");
    let _k = "c30".to_string();
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a: String = "c10".to_string();
    let b: String = source_string();
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:129:8 ctrl_1");
    let _k = source();
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:144:8 ctrl_2");
    let _k = source_string();
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    sink_string(r);
}
