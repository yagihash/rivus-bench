use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // break carries the value of the loop expression.
    let mut n = 0;
    let v = loop {
        t(2);
        if n >= 2 || d() {
            t(3);
            break n;
        }
        t(4);
        n += 1;
    };
    if v > 0 {
        t(5);
    }
    t(9);
}
