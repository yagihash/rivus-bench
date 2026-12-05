use crate::rt::{p, t};
trait Named {
    fn id(&self) -> i32;
}

trait Loud {
    fn id(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn id(&self) -> i32 {
        let _a = p("fixture.rs:13:8 id");
        t(5);
        1
    }
}

impl Loud for Dog {
    fn id(&self) -> i32 {
        let _a = p("fixture.rs:21:8 id");
        t(6);
        2
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let a = <Dog as Named>::id(&Dog);
    let b = <Dog as Loud>::id(&Dog);
    t(100 + a + b);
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

pub fn flow_receiver() {
    let _a = p("fixture.rs:53:8 flow_receiver");
    let dog = FlDog { v: source() };
    let u: i64 = 20;
    let r = <FlDog as FlN>::fl_n(&dog);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:61:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let u: i64 = source();
    let r = <FlDog as FlN>::fl_n(&dog);
    sink(r);
}
