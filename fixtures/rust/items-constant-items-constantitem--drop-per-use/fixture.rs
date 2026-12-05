use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with.
struct D(i32);

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:7:8 drop");
        t(self.0);
    }
}

// Every use of a constant is a new value, made where it is used: the `let` has one that lives to the end of the function, and the
// field read has a temporary that is dropped at the end of its statement.
const C: D = D(7);

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    let _a = C;
    let n = C.0;
    t(100 + n);
    t(9);
}
