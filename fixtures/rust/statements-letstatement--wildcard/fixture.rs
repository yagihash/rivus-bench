use crate::rt::{p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

fn make(id: i32) -> D {
    let _a = p("fixture.rs:16:4 make");
    D { id }
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    // `_` binds nothing: the value is a temporary of the statement and is dropped at its end.
    let _ = make(11);
    t(2);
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
        let _a = p("fixture.rs:40:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

pub fn flow_drop_at_once() {
    let _a = p("fixture.rs:47:8 flow_drop_at_once");
    let log = std::cell::Cell::new(0);
    let _ = Gd { v: source(), log: &log };
    let b = Gd { v: 20, log: &log };
    sink(log.get());
    let _ = &b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:56:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    let _ = Gd { v: 10, log: &log };
    let b = Gd { v: source(), log: &log };
    sink(log.get());
    let _ = &b;
}
