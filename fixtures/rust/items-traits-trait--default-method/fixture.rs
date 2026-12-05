use crate::rt::{p, t};
trait Speak {
    fn name(&self) -> i32;

    // A default method: it has a body in the trait, and it calls the required `name`, which the impl decides.
    fn speak(&self) -> i32 {
        let _a = p("fixture.rs:6:8 speak");
        t(5);
        self.name()
    }
}

struct Dog;

impl Speak for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:16:8 name");
        t(6);
        1
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let v = Dog.speak();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlG {
    fn fl_v(&self) -> i64;
    fn fl_twice(&self) -> i64 {
        let _a = p("fixture.rs:37:8 FlG::fl_twice");
        self.fl_v() * 2
    }
}
struct FlCell { v: i64 }
impl FlG for FlCell {
    fn fl_v(&self) -> i64 { self.v }
}

pub fn flow_receiver() {
    let _a = p("fixture.rs:47:8 flow_receiver");
    let c = FlCell { v: source() };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:55:8 ctrl_1");
    let c = FlCell { v: 10 };
    let u: i64 = source();
    let r = c.fl_twice();
    sink(r);
}
