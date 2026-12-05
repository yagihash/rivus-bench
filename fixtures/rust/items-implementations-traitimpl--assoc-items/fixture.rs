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
