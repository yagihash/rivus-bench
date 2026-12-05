use crate::rt::{d, p, t};

// A `const fn` cannot call the probe (`p` is not `const`), so its body has none: a call made at run time is not seen, and the call made
// by the evaluation of `NINE` at compile time is not a call of the program at all, so neither is in the truth.
const fn square(x: i32) -> i32 {
    x * x
}

const NINE: i32 = square(3);

pub fn fixture() {
    let _a = p("fixture.rs:11:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    t(100 + NINE);
    let y = square(x);
    t(200 + y);
    t(9);
}
