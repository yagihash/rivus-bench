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

// The value is dropped while the panic unwinds the function.
fn risky() {
    let _a = p("fixture.rs:17:4 risky");
    let _g = D { id: 11 };
    t(2);
    if d() {
        panic!("unwinding");
    }
    t(3);
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    risky();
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
        let _a = p("fixture.rs:44:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

pub fn flow_unwind() {
    let _a = p("fixture.rs:51:8 flow_unwind");
    let log = std::cell::Cell::new(0);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:55:46 closure");
        let _g = Gd { v: source(), log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    sink(log.get());
    let _ = &b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:65:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    let b = Gd { v: source(), log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:69:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    sink(log.get());
    let _ = &b;
}
