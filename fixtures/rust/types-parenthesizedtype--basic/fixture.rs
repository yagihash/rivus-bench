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

fn inc(x: i32) -> i32 {
    let _a = p("fixture.rs:14:4 inc");
    t(3);
    x + 1
}

// Parentheses in a type group it and change nothing at run time: the same drop, and the same call through the pointer.
#[allow(unused_parens)]
pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let _a: (D) = D(11);
    let f: (fn(i32) -> i32) = inc;
    let n: &(i32) = &5;
    t(2);
    if d() {
        t(100 + f(*n));
    }
    t(9);
}
