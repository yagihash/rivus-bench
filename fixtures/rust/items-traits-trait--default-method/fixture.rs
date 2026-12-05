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
