use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops (the calls of `drop` are made by the compiler, at the end of the scope).
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

// A parameter is dropped at the end of the function it was moved into.
fn consume(_v: D) {
    let _a = p("fixture.rs:17:4 consume");
    t(5);
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let a = D { id: 11 };
    let b = D { id: 12 };
    let c = D { id: 13 };
    // A value that was moved away is not dropped at the end of its scope.
    consume(a);
    if d() {
        // `drop` is a function of std: it takes the value and ends its scope.
        drop(b);
        t(2);
    }
    t(9);
}
