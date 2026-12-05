use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Fn: the closure only reads what it captures (a shared borrow), so it can be called again and again.
    let base = 10;
    let add = |x: i32, (lo, hi): (i32, i32)| {
        let _a = p("fixture.rs:8:15 closure");
        t(2);
        if d() {
            t(3);
        }
        x + base + lo + hi
    };
    let a = add(1, (2, 3));
    t(100 + a);
    let b = add(4, (5, 6));
    t(100 + b);
    t(9);
}
