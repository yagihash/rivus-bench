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
    // `_x` is a binding: the value lives until the end of the block.
    let _x = make(12);
    t(2);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:36:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:42:8 acc");
        format!("{}{}", self, v)
    }
}
struct Gd<'a, T: Acc> {
    v: T,
    log: &'a std::cell::Cell<T>,
}

impl<T: Acc> Drop for Gd<'_, T> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:53:8 drop");
        let o = self.log.take();
        let n = o.acc(&self.v);
        self.log.set(n);
    }
}

pub fn flow_drop_at_scope_end() {
    let _a = p("fixture.rs:61:8 flow_drop_at_scope_end");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    {
        let _x = Gd { v: source(), log: &log };
    }
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_drop_at_scope_end_string() {
    let _a = p("fixture.rs:74:8 flow_drop_at_scope_end_string");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: "c20".to_string(), log: &log };
    {
        let _x = Gd { v: source_string(), log: &log };
    }
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:87:8 ctrl_1");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: source(), log: &log };
    {
        let _x = Gd { v: 10, log: &log };
    }
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:100:8 ctrl_2");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: source_string(), log: &log };
    {
        let _x = Gd { v: "c10".to_string(), log: &log };
    }
    let r = log.take();
    sink_string(r);
    let _ = &b;
}
