use crate::rt::{d, p, t};

trait Named {
    fn name(&self) -> i32;

    // The vtable of `dyn Named` has an entry for `speak` too: the one of the impl's type, with this body.
    fn speak(&self) -> i32 {
        let _a = p("fixture.rs:7:8 speak");
        t(5);
        self.name()
    }
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:17:8 name");
        t(6);
        1
    }
}

struct Cat;

impl Named for Cat {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:27:8 name");
        t(7);
        2
    }
}

// Which impl runs is decided by `d()` at run time: the call through the trait object reaches `Dog`'s or `Cat`'s.
pub fn fixture() {
    let _a = p("fixture.rs:35:8 fixture");
    t(1);
    let x: Box<dyn Named> = if d() {
        Box::new(Dog)
    } else {
        Box::new(Cat)
    };
    let v = x.speak();
    t(100 + v);
    t(9);
}
