use crate::rt::{p, t};

struct Counter {
    n: i32,
}

// An inherent impl: an associated constant, an associated function (no `self`, called as `Counter::new`)
// and a method (called on a value).
impl Counter {
    const START: i32 = 10;

    fn new() -> Counter {
        let _a = p("fixture.rs:12:8 new");
        t(5);
        Counter { n: Counter::START }
    }

    fn get(&self) -> i32 {
        let _a = p("fixture.rs:18:8 get");
        t(6);
        self.n
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:25:8 fixture");
    t(1);
    let c = Counter::new();
    let v = c.get();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct FlCell { v: i64 }
impl FlCell {
    const K: i64 = 3;
    fn fl_new(v: i64) -> FlCell { FlCell { v } }
    fn fl_sum(&self) -> i64 { self.v + Self::K }
}

pub fn flow_new_sum() {
    let _a = p("fixture.rs:45:8 flow_new_sum");
    let c = FlCell::fl_new(source());
    let u: i64 = 20;
    let r = c.fl_sum();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:53:8 ctrl_1");
    let c = FlCell::fl_new(10);
    let u: i64 = source();
    let r = c.fl_sum();
    sink(r);
}
