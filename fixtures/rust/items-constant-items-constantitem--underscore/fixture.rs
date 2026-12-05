use crate::rt::{d, p, t};

// A `const fn` is evaluated at compile time where a constant needs it; its body has no probe, and there is no call of it at run time.
const fn len_of(x: usize) -> usize {
    x + 1
}

const _: usize = len_of(5);

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut n = 1;
    if d() {
        n = 2;
    }
    t(100 + n);
    t(9);
}
