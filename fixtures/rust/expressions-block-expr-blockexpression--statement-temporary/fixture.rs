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

use crate::rt::{sink, source};

struct Gd<'a> {
    v: i64,
    log: &'a std::cell::Cell<i64>,
}

impl Drop for Gd<'_> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:45:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

pub fn flow_statement_end() {
    let _a = p("fixture.rs:52:8 flow_statement_end");
    let log = std::cell::Cell::new(0);
    let _n = (Gd { v: source(), log: &log }).v;
    let b = Gd { v: 20, log: &log };
    sink(log.get());
    let _ = &b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:61:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    let _n = (Gd { v: 10, log: &log }).v;
    let b = Gd { v: source(), log: &log };
    sink(log.get());
    let _ = &b;
}
