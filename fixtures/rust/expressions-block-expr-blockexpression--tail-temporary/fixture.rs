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

pub fn flow_tail_temporary() {
    let _a = p("fixture.rs:55:8 flow_tail_temporary");
    let _k = 30;
    let log = std::cell::Cell::new(0);
    let _r = {
        let _l = Gd { v: 20, log: &log };
        Gd { v: source(), log: &log }.v
    };
    sink(log.get());
}

pub fn flow_local() {
    let _a = p("fixture.rs:66:8 flow_local");
    let _k = 30;
    let log = std::cell::Cell::new(0);
    let _r = {
        let _l = Gd { v: source(), log: &log };
        Gd { v: 10, log: &log }.v
    };
    sink(log.get());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:77:8 ctrl_1");
    let _k = source();
    let log = std::cell::Cell::new(0);
    let _r = {
        let _l = Gd { v: 20, log: &log };
        Gd { v: 10, log: &log }.v
    };
    sink(log.get());
}
