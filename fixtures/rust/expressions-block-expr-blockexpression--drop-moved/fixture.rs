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

use crate::rt::{sink, source};

struct Gd<'a> {
    v: i64,
    log: &'a std::cell::Cell<i64>,
}

impl Drop for Gd<'_> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:48:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

fn fl_consume(_v: Gd<'_>) {
    let _a = p("fixture.rs:55:4 fl_consume");
}

pub fn flow_moved_into_call() {
    let _a = p("fixture.rs:59:8 flow_moved_into_call");
    let log = std::cell::Cell::new(0);
    let a = Gd { v: source(), log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    sink(log.get());
    let _ = &c;
}

pub fn flow_std_drop() {
    let _a = p("fixture.rs:71:8 flow_std_drop");
    let log = std::cell::Cell::new(0);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: source(), log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    sink(log.get());
    let _ = &c;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:83:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: source(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    sink(log.get());
    let _ = &c;
}
