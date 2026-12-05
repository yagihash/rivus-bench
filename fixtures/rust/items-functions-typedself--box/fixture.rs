use crate::rt::{p, t};

struct S {
    v: i32,
}

impl S {
    // `self: Box<Self>`: the receiver is a box, and `b.m()` moves the box into the call.
    fn m(self: Box<Self>) -> i32 {
        let _a = p("fixture.rs:9:8 m");
        t(5);
        self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let s = Box::new(S { v: 1 });
    let v = s.m();
    t(100 + v);
    t(9);
}
