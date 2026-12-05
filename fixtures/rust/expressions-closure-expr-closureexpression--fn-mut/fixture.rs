use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // FnMut: the closure changes what it captures (a unique borrow), so it has to be `mut` to be called.
    let mut total = 0;
    let mut bump = |by: i32| {
        let _a = p("fixture.rs:8:20 closure");
        t(2);
        total += by;
        if d() {
            t(3);
        }
    };
    bump(1);
    bump(2);
    t(100 + total);
    t(9);
}
