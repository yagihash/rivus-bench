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

// A slice is borrowed: the function reads through `&[D]` and nothing is dropped when it returns; the owner of the array drops its elements.
fn first(xs: &[D]) -> i32 {
    let _a = p("fixture.rs:15:4 first");
    t(3);
    xs[0].0
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    let x = D(11);
    let y = D(12);
    let a = [x, y];
    t(2);
    let mut n = 0;
    if d() {
        n = first(&a[..]);
    }
    t(100 + n);
    t(9);
}
