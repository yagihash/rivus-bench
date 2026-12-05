use crate::rt::{d, p, t};

// `extern crate self as name` names the crate itself, so a path through it reaches the function of the fixture.
extern crate self as me;

fn helper(x: i32) -> i32 {
    let _a = p("fixture.rs:6:4 helper");
    t(2);
    x + 1
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let y = me::fixture::helper(x);
    t(100 + y);
    t(9);
}
