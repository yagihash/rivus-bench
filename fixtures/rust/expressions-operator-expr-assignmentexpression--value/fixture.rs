use crate::rt::{d, p, t};

// `=` stores the value of the right operand, which is evaluated first, in the place of the left one.
fn value() -> i32 {
    let _a = p("fixture.rs:4:4 value");
    t(5);
    7
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut x = 6;
    if d() {
        x = 8;
    }
    t(x);
    x =
        value();
    t(100 + x);
    t(9);
}
