use crate::rt::{d, p, t};

trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:10:8 name");
        t(6);
        1
    }
}

struct Cat;

impl Named for Cat {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:20:8 name");
        t(7);
        2
    }
}

fn call(x: &dyn Named) -> i32 {
    let _a = p("fixture.rs:27:4 call");
    t(8);
    x.name()
}

// Which impl runs is decided by `d()` at run time: the call through the trait object reaches `Dog`'s or `Cat`'s.
pub fn fixture() {
    let _a = p("fixture.rs:34:8 fixture");
    t(1);
    let dog = Dog;
    let cat = Cat;
    let x: &dyn Named = if d() { &dog } else { &cat };
    let v = call(x);
    t(100 + v);
    t(9);
}
