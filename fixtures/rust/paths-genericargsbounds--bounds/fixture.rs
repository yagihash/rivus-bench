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

trait Shape {
    type Unit;

    fn unit(&self) -> Self::Unit;
}

struct Square;

impl Shape for Square {
    type Unit = Dog;

    fn unit(&self) -> Dog {
        let _a = p("fixture.rs:28:8 unit");
        t(6);
        Dog
    }
}

// `Unit: Named` bounds the associated type of the bound.
fn name_of(s: &impl Shape<Unit: Named>) -> i32 {
    let _a = p("fixture.rs:36:4 name_of");
    t(7);
    let u = s.unit();
    u.name()
}

pub fn fixture() {
    let _a = p("fixture.rs:43:8 fixture");
    t(1);
    let v = name_of(&Square);
    t(100 + v);
    t(9);
}
