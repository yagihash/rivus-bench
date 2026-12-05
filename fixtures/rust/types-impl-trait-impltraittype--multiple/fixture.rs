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

trait Loud {
    fn volume(&self) -> i32;
}

impl Loud for Dog {
    fn volume(&self) -> i32 {
        let _a = p("fixture.rs:22:8 volume");
        t(6);
        2
    }
}

fn describe(x: impl Named + Loud) -> i32 {
    let _a = p("fixture.rs:29:4 describe");
    t(7);
    let n = x.name();
    n + x.volume()
}

pub fn fixture() {
    let _a = p("fixture.rs:36:8 fixture");
    t(1);
    let v = describe(Dog);
    t(100 + v);
    t(9);
}
