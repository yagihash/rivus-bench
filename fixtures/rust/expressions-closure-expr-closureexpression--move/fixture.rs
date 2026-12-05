use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // move: the closure owns a copy of the captured value, so changing it leaves the original alone.
    let mut n = 1;
    let mut count = move || {
        let _a = p("fixture.rs:8:26 closure");
        t(2);
        n += 1;
        if d() {
            t(3);
        }
        n
    };
    let a = count();
    let b = count();
    t(100 + a + b);
    t(200 + n);
    t(9);
}
