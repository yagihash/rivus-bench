use crate::rt::{p, t};

trait Shape {
    type Unit;
    const SIDES: i32;

    fn area(&self, side: Self::Unit) -> i32;
}

struct Square;

// The associated type and const are items of the impl: the compiler resolves them, and the only call is the method.
impl Shape for Square {
    type Unit = i32;
    const SIDES: i32 = 4;

    fn area(&self, side: Self::Unit) -> i32 {
        let _a = p("fixture.rs:17:8 area");
        t(5);
        side * side
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let a = Square.area(3);
    t(100 + a);
    t(200 + Square::SIDES);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlT {
    type Out;
    const K: i64;
    fn fl_get(&self) -> Self::Out;
}
struct FlCell<T> { v: T }
impl FlT for FlCell<i64> {
    type Out = i64;
    const K: i64 = 3;
    fn fl_get(&self) -> i64 { self.v + Self::K }
}
impl FlT for FlCell<String> {
    type Out = String;
    const K: i64 = 3;
    fn fl_get(&self) -> String {
        let _a = p("fixture.rs:51:8 FlCell::fl_get");
        format!("{}{}", self.v, Self::K)
    }
}

pub fn flow_receiver() {
    let _a = p("fixture.rs:57:8 flow_receiver");
    let c = FlCell { v: source() };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn flow_receiver_string() {
    let _a = p("fixture.rs:65:8 flow_receiver_string");
    let c = FlCell { v: source_string() };
    let u: String = "c20".to_string();
    let r = c.fl_get();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:73:8 ctrl_1");
    let c = FlCell { v: 10 };
    let u: i64 = source();
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:81:8 ctrl_2");
    let c = FlCell { v: "c10".to_string() };
    let u: String = source_string();
    let r = c.fl_get();
    sink_string(r);
}
