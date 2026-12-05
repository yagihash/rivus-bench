use crate::rt::{p, t};

struct S {
    v: i32,
}

impl S {
    // `self: &Self` is the same receiver as `&self`, written with its type.
    fn m(self: &Self) -> i32 {
        let _a = p("fixture.rs:9:8 m");
        t(5);
        self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let s = S { v: 1 };
    let v = s.m();
    t(100 + v);
    t(9);
}
