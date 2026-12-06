use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops. `get` borrows the value: a value that is made in the expression that calls it is a temporary.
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
    // Edition 2024: the temporary of the scrutinee is dropped before the `else` branch (in 2021 it lived to the end of the whole `if let`).
    if let Some(_v) = (D { id: 11 }).get(d()) {
        t(2);
    } else {
        t(3);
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
        let _a = p("fixture.rs:45:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

impl Gd<'_> {
    fn fl_get(&self, ok: bool) -> Option<i64> {
        let _a = p("fixture.rs:53:8 fl_get");
        if ok { Some(self.v) } else { None }
    }
}

pub fn flow_before_else() {
    let _a = p("fixture.rs:59:8 flow_before_else");
    let log = std::cell::Cell::new(0);
    let _k = Gd { v: 20, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: source(), log: &log }).fl_get(false) {
        -1
    } else {
        log.get()
    };
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:71:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    let _k = Gd { v: source(), log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: 10, log: &log }).fl_get(false) {
        -1
    } else {
        log.get()
    };
    sink(r);
}
