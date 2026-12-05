use crate::rt::{p, t};
trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:9:8 name");
        t(5);
        1
    }
}

// A lifetime, a type and a const parameter, in this order.
fn run<'a, T: Named, const N: usize>(x: &'a T) -> i32 {
    let _a = p("fixture.rs:17:4 run");
    t(7);
    x.name() + N as i32
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let v = run::<Dog, 10>(&Dog);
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
fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> i64 {
    let _a = p("fixture.rs:46:4 fl_mix");
    x.fl_n() + N as i64
}

pub fn flow_call() {
    let _a = p("fixture.rs:51:8 flow_call");
    let dog = FlDog { v: source() };
    let u: i64 = 20;
    let r = fl_mix::<FlDog, 2>(&dog);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:59:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let u: i64 = source();
    let r = fl_mix::<FlDog, 2>(&dog);
    sink(r);
}
