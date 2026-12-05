use crate::rt::{p, t};
// An associated type and an associated constant: the impl chooses both, and `Self::Unit` is the type it chose.
trait Shape {
    type Unit;
    const SIDES: i32;

    fn area(&self) -> Self::Unit;
}

struct Square {
    side: i32,
}

impl Shape for Square {
    type Unit = i32;
    const SIDES: i32 = 4;

    fn area(&self) -> i32 {
        let _a = p("fixture.rs:18:8 area");
        t(5);
        self.side * self.side
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:25:8 fixture");
    t(1);
    let a = Square { side: 3 }.area();
    t(Square::SIDES + a);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlT {
    type Out;
    const K: i64;
    fn fl_get(&self) -> Self::Out;
}
struct FlCell { v: i64 }
impl FlT for FlCell {
    type Out = i64;
    const K: i64 = 3;
    fn fl_get(&self) -> i64 { self.v + Self::K }
}

pub fn flow_receiver() {
    let _a = p("fixture.rs:49:8 flow_receiver");
    let c = FlCell { v: source() };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:57:8 ctrl_1");
    let c = FlCell { v: 10 };
    let u: i64 = source();
    let r = c.fl_get();
    sink(r);
}
