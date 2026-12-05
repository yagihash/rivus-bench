use crate::rt::{d, p, t};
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

trait Shape {
    type Unit;

    fn unit(&self) -> Self::Unit;
}

struct Square;

impl Shape for Square {
    type Unit = Dog;

    fn unit(&self) -> Dog {
        let _a = p("fixture.rs:27:8 unit");
        t(6);
        Dog
    }
}

// A bound on a projection (`S::Unit`) can only be written in a where clause.
fn name_of<S: Shape>(s: &S) -> i32 where S::Unit: Named {
    let _a = p("fixture.rs:35:4 name_of");
    t(7);
    let u = s.unit();
    u.name()
}

pub fn fixture() {
    let _a = p("fixture.rs:42:8 fixture");
    t(1);
    let v = name_of(&Square);
    t(100 + v);
    t(9);
}
