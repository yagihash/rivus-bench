use crate::rt::{p, t};

struct S {
    v: i32,
}

impl S {
    fn m(&mut self) -> i32 {
        let _a = p("fixture.rs:8:8 m");
        t(5);
        self.v += 1;
        self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let mut s = S { v: 1 };
    let v = s.m();
    t(100 + v);
    t(9);
}
