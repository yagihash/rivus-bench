use crate::rt::{p, t};
trait Shape {
    type Unit;

    fn area(&self) -> Self::Unit;
}

struct Square;

impl Shape for Square {
    type Unit = i32;

    fn area(&self) -> i32 {
        let _a = p("fixture.rs:13:8 area");
        t(5);
        4
    }
}

// `<S as Shape>::Unit` names the associated type of S through the trait that has it.
fn area_of<S: Shape>(s: &S) -> <S as Shape>::Unit {
    let _a = p("fixture.rs:21:4 area_of");
    t(6);
    s.area()
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    let v = area_of(&Square);
    t(100 + v);
    t(9);
}
