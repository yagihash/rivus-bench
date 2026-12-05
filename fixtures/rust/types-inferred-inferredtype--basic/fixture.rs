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

// `_` leaves the type to the compiler; the values are the same as with the type written out, and so are their drops.
pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let _a: _ = D(11);
    let _b: [_; 1] = [D(12)];
    let n: _ = 5;
    t(2);
    if d() {
        t(100 + n);
    }
    t(9);
}
