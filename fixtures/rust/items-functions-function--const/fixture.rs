use crate::rt::{d, p, t};

// A `const fn` cannot call the probe (`p` is not `const`), so its body has none and a call of it at run time would not be seen: the fixture
// must not make one. It uses `square` only in a constant, which is evaluated at compile time and is not a call of the program.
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
    t(100 + NINE + x);
    t(9);
}
