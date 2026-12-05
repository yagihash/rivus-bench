use crate::rt::{p, t};

trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:10:8 name");
        t(5);
        1
    }
}

// `impl Named` in return position: the caller only knows it is a Named; the value is a Dog.
fn make() -> impl Named {
    let _a = p("fixture.rs:18:4 make");
    t(7);
    Dog
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let x = make();
    let v = x.name();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlN {
    fn fl_n(&self) -> i64;
}
struct FlDog { v: i64 }
struct FlCat { v: i64 }
impl FlN for FlDog {
    fn fl_n(&self) -> i64 { self.v }
}
impl FlN for FlCat {
    fn fl_n(&self) -> i64 { self.v + 1 }
}
fn fl_make(v: i64) -> impl FlN { FlDog { v } }

pub fn flow_call_return() {
    let _a = p("fixture.rs:50:8 flow_call_return");
    let a: i64 = source();
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:59:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}
