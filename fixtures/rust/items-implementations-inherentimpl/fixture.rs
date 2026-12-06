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
struct FlCell<T> { v: T }
impl<T: Acc> FlCell<T> {
    const K: i64 = 3;
    fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
    fn fl_sum(&self) -> T {
        let _a = p("fixture.rs:55:8 FlCell::fl_sum");
        let _k = Self::K;
        self.v.acc(&self.v)
    }
}

pub fn flow_new_sum() {
    let _a = p("fixture.rs:62:8 flow_new_sum");
    let a: i64 = source();
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    sink(r);
}

pub fn flow_new_sum_string() {
    let _a = p("fixture.rs:71:8 flow_new_sum_string");
    let a: String = source_string();
    let c = FlCell::fl_new(a);
    let u: String = "c20".to_string();
    let r = c.fl_sum();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:80:8 ctrl_1");
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = source();
    let r = c.fl_sum();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:89:8 ctrl_2");
    let a: String = "c10".to_string();
    let c = FlCell::fl_new(a);
    let u: String = source_string();
    let r = c.fl_sum();
    sink_string(r);
}
