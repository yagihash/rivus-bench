use crate::rt::{d, p, t};

// `cfg_attr` can carry a `cfg`: `cfg_attr(true, cfg(false))` removes the item, as `cfg(false)` does, and `cfg_attr(false, cfg(false))` keeps it.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:4:4 step");
    t(n);
    n
}

#[cfg_attr(debug_assertions, cfg(any()))]
fn pick() -> i32 {
    let _a = p("fixture.rs:11:4 pick");
    t(2);
    0
}

#[cfg_attr(not(debug_assertions), cfg(any()))]
fn pick() -> i32 {
    let _a = p("fixture.rs:18:4 pick");
    t(3);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let n = pick();
    if d() {
        step(4 + n);
    }
    t(9);
}
