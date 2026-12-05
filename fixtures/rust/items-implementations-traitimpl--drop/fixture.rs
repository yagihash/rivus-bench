use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`: the call of `drop` is made by the compiler when the value goes out
// of scope. The mark in `drop` is the one the value is made with, so the marks of the run give the order of the drops.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let x = D { id: 11 };
    if d() {
        let _b = D { id: 12 };
        t(2);
    }
    t(9);
}
