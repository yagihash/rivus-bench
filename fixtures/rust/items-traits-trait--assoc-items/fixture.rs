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
