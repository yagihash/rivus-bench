use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // An expression with a block is a statement without `;` (its value is `()`).
    if d() {
        t(2);
    }
    match d() {
        true => t(3),
        false => t(4),
    }
    t(9);
}
