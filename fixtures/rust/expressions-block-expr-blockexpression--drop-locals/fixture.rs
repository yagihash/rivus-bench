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

use crate::rt::{sink, source};

struct Gd<'a> {
    v: i64,
    log: &'a std::cell::Cell<i64>,
}

impl Drop for Gd<'_> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:39:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

pub fn flow_drop_first() {
    let _a = p("fixture.rs:46:8 flow_drop_first");
    let _k = 30;
    let log = std::cell::Cell::new(0);
    {
        let _x = Gd { v: source(), log: &log };
        let _y = Gd { v: 20, log: &log };
    }
    sink(log.get());
}

pub fn flow_drop_last() {
    let _a = p("fixture.rs:57:8 flow_drop_last");
    let _k = 30;
    let log = std::cell::Cell::new(0);
    {
        let _x = Gd { v: 10, log: &log };
        let _y = Gd { v: source(), log: &log };
    }
    sink(log.get());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:68:8 ctrl_1");
    let _k = source();
    let log = std::cell::Cell::new(0);
    {
        let _x = Gd { v: 10, log: &log };
        let _y = Gd { v: 20, log: &log };
    }
    sink(log.get());
}
