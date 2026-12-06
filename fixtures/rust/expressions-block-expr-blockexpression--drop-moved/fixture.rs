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

// A parameter is dropped at the end of the function it was moved into.
fn consume(_v: D) {
    let _a = p("fixture.rs:17:4 consume");
    t(5);
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let a = D { id: 11 };
    let b = D { id: 12 };
    let c = D { id: 13 };
    // A value that was moved away is not dropped at the end of its scope.
    consume(a);
    if d() {
        // `drop` is a function of std: it takes the value and ends its scope.
        drop(b);
        t(2);
    }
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

fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
    let _a = p("fixture.rs:69:4 fl_consume");
}

pub fn flow_moved_into_call() {
    let _a = p("fixture.rs:73:8 flow_moved_into_call");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: source(), log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn flow_std_drop() {
    let _a = p("fixture.rs:87:8 flow_std_drop");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: source(), log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn flow_moved_into_call_string() {
    let _a = p("fixture.rs:101:8 flow_moved_into_call_string");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: source_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn flow_std_drop_string() {
    let _a = p("fixture.rs:115:8 flow_std_drop_string");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: source_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:129:8 ctrl_1");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: source(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:143:8 ctrl_2");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: source_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}
