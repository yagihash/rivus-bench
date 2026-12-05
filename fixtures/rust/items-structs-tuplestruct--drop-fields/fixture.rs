use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops.
struct D(i32);

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:8:8 drop");
        t(self.0);
    }
}

// The fields of a tuple struct are dropped in the order of their position, whatever the order of the expression that made the value.
struct Pair(D, D);

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    let second = D(12);
    let first = D(11);
    let _p = Pair(first, second);
    t(2);
    if d() {
        t(3);
    }
    t(9);
}
