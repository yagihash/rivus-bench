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

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:40:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:46:8 acc");
        format!("{}{}", self, v)
    }
}
struct Gd<'a, T: Acc> {
    v: T,
    log: &'a std::cell::Cell<T>,
}

impl<T: Acc> Drop for Gd<'_, T> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:57:8 drop");
        let o = self.log.take();
        let n = o.acc(&self.v);
        self.log.set(n);
    }
}

pub fn flow_unwind() {
    let _a = p("fixture.rs:65:8 flow_unwind");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:70:46 closure");
        let _g = Gd { v: source(), log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_unwind_string() {
    let _a = p("fixture.rs:81:8 flow_unwind_string");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: "c20".to_string(), log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:86:46 closure");
        let _g = Gd { v: source_string(), log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:97:8 ctrl_1");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: source(), log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:102:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:113:8 ctrl_2");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: source_string(), log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:118:46 closure");
        let _g = Gd { v: "c10".to_string(), log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink_string(r);
    let _ = &b;
}
