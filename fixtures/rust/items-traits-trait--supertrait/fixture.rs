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
