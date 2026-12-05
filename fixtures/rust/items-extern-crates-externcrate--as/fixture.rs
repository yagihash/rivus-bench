use crate::rt::{d, p, t};

// `extern crate` of std is implicit in every crate; naming it adds nothing to the run, and `as` only gives it another name.
extern crate std as stdlib;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    t(100 + stdlib::cmp::max(x, 3));
    t(9);
}
