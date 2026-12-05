use crate::rt::{p, t};

// A borrow takes the address of a place and calls nothing, so the fixture only has the borrow, bound to a variable.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut x = 1;
    let _r = &raw mut x;
    t(9);
}
