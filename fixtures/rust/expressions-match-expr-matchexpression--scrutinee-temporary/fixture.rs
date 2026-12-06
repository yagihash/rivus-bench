use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`, as in `IfExpression#if-let-temporary`. The mark in `drop` is the one the value is made with,
// so the marks of the run give the order of the drops. `get` borrows the value: a value that is made in the expression that calls it is a temporary.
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
    // Edition 2024 changed the `if let` scrutinee and the tail expression of a block, not this one: the temporary of the scrutinee of a
    // `match` lives to the end of the whole `match`, so it is dropped after the arm has run (`IfExpression#if-let-temporary`: before the `else` branch).
    match (D { id: 11 }).get(d()) {
        Some(_v) => {
            t(2);
        }
        None => {
            t(3);
        }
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
        let _a = p("fixture.rs:49:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

impl Gd<'_> {
    fn fl_get(&self, ok: bool) -> Option<i64> {
        let _a = p("fixture.rs:57:8 fl_get");
        if ok { Some(self.v) } else { None }
    }
}

pub fn flow_after_arm() {
    let _a = p("fixture.rs:63:8 flow_after_arm");
    let log = std::cell::Cell::new(0);
    let b = Gd { v: 20, log: &log };
    match (Gd { v: source(), log: &log }).fl_get(false) {
        Some(_v) => {}
        None => log.set(7),
    }
    sink(log.get());
    let _ = &b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:75:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    let b = Gd { v: source(), log: &log };
    match (Gd { v: 10, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => log.set(7),
    }
    sink(log.get());
    let _ = &b;
}
