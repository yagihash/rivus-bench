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

struct Cat;

impl Named for Cat {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:20:8 name");
        t(6);
        2
    }
}

// `impl Named` in argument position is an anonymous type parameter: one copy of `describe` per type it is called with.
fn describe(x: impl Named) -> i32 {
    let _a = p("fixture.rs:28:4 describe");
    t(7);
    x.name()
}

pub fn fixture() {
    let _a = p("fixture.rs:34:8 fixture");
    t(1);
    let a = describe(Dog);
    let b = describe(Cat);
    t(100 + a + b);
    t(9);
}
