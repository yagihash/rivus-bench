use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

fn make(id: i32) -> D {
    let _a = p("fixture.rs:15:4 make");
    D { id }
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    // With `;` the value of the expression is dropped at the end of the statement.
    make(11);
    t(2);
    if d() {
        make(12);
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
        let _a = p("fixture.rs:43:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

pub fn flow_drop_value() {
    let _a = p("fixture.rs:50:8 flow_drop_value");
    let log = std::cell::Cell::new(0);
    Gd { v: source(), log: &log };
    let b = Gd { v: 20, log: &log };
    sink(log.get());
    let _ = &b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:59:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    Gd { v: 10, log: &log };
    let b = Gd { v: source(), log: &log };
    sink(log.get());
    let _ = &b;
}
