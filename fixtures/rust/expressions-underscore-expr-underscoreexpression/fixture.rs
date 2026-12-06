use crate::rt::{p, t};

fn one() -> i32 {
    let _a = p("fixture.rs:3:4 one");
    t(5);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    // `_ = e;` evaluates e and drops the value; nothing is bound.
    _ = one();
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
        let _a = p("fixture.rs:27:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

pub fn flow_destructure() {
    let _a = p("fixture.rs:34:8 flow_destructure");
    let log = std::cell::Cell::new(0);
    let x: i64;
    (x, _) = (source(), 20);
    _ = Gd { v: 30, log: &log };
    sink(x ^ log.get());
}

pub fn flow_drop_value() {
    let _a = p("fixture.rs:43:8 flow_drop_value");
    let log = std::cell::Cell::new(0);
    let x: i64;
    (x, _) = (10, 20);
    _ = Gd { v: source(), log: &log };
    sink(x ^ log.get());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:52:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    let x: i64;
    (x, _) = (10, source());
    _ = Gd { v: 30, log: &log };
    sink(x ^ log.get());
}
