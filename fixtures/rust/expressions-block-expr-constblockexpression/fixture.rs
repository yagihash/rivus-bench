use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut a = 1;
    if d() {
        a = 2;
    }
    // The body of a const block is evaluated at compile time; at run time it is only a value.
    let v = a + const { 2 * 3 };
    t(100 + v);
    t(9);
}
