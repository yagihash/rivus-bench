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

// `impl Named` in return position: the caller only knows it is a Named; the value is a Dog.
fn make() -> impl Named {
    let _a = p("fixture.rs:18:4 make");
    t(7);
    Dog
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let x = make();
    let v = x.name();
    t(100 + v);
    t(9);
}
