use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    while n < 2 && d() {
        t(2);
        n += 1;
    }
    t(9);
}
