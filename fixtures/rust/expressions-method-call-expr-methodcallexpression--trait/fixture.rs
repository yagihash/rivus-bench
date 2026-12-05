use crate::rt::{p, t};

struct S {
    v: i32,
}

trait Named {
    fn name(&self) -> i32;
}

impl Named for S {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:12:8 name");
        t(5);
        self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:19:8 fixture");
    t(1);
    // A method of a trait that S implements.
    let s = S { v: 1 };
    let v = s.name();
    t(100 + v);
    t(9);
}
