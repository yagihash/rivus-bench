use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`: the mark in `drop` is the id of the value that is dropped.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

struct S {
    f: D,
}

fn consume(_v: D) {
    let _a = p("fixture.rs:19:4 consume");
    t(5);
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut a = D { id: 11 };
    t(a.id);
    // `=` drops the old value of the place, after the right operand was evaluated.
    a = D { id: 12 };
    t(a.id);
    let mut b = D { id: 13 };
    if d() {
        consume(b);
        t(2);
    }
    // The old value is dropped only if it was not moved away.
    b = D { id: 14 };
    t(b.id);
    let mut s = S { f: D { id: 15 } };
    s.f = D { id: 16 };
    t(s.f.id);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct OvD<'a>(i64, &'a std::cell::Cell<i64>);

impl Drop for OvD<'_> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:53:8 drop");
        let v = self.1.get();
        self.1.set(v * 100000 + self.0);
    }
}

pub fn flow_drop_old() {
    let _a = p("fixture.rs:60:8 flow_drop_old");
    let a: i64 = source();
    let b: i64 = 20;
    let _k = 30;
    let log = std::cell::Cell::new(0);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    sink(log.get());
}

pub fn flow_drop_new() {
    let _a = p("fixture.rs:75:8 flow_drop_new");
    let a: i64 = 10;
    let b: i64 = source();
    let _k = 30;
    let log = std::cell::Cell::new(0);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    sink(log.get());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:90:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = source();
    let log = std::cell::Cell::new(0);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    sink(log.get());
}
