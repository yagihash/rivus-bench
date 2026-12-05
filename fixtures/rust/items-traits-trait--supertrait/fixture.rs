use crate::rt::{p, t};
trait Named {
    fn name(&self) -> i32;
}

// A supertrait: every Greeter is a Named, so a default method of Greeter can call `name`.
trait Greeter: Named {
    fn greet(&self) -> i32 {
        let _a = p("fixture.rs:8:8 greet");
        t(5);
        self.name() + 10
    }
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:18:8 name");
        t(6);
        1
    }
}

impl Greeter for Dog {}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    let v = Dog.greet();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlSup {
    fn fl_a(&self) -> i64;
}
trait FlSub: FlSup {
    fn fl_b(&self) -> i64 {
        let _a = p("fixture.rs:43:8 FlSub::fl_b");
        self.fl_a() + 1
    }
}
struct FlCell { v: i64 }
impl FlSup for FlCell {
    fn fl_a(&self) -> i64 { self.v }
}
impl FlSub for FlCell {}

pub fn flow_receiver() {
    let _a = p("fixture.rs:54:8 flow_receiver");
    let c = FlCell { v: source() };
    let u: i64 = 20;
    let r = c.fl_b();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:62:8 ctrl_1");
    let c = FlCell { v: 10 };
    let u: i64 = source();
    let r = c.fl_b();
    sink(r);
}
