use crate::rt::{d, p, t};

// A `const fn` is evaluated at compile time where a constant needs it; its body has no probe, and there is no call of it at run time.
const fn len_of(x: usize) -> usize {
    x + 1
}

const LEN: usize = len_of(2);

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let a = [0; LEN];
    t(100 + a.len() as i32);
    t(9);
}
