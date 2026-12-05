use crate::rt::{p, t};

// A literal has no control flow and calls nothing: the fixture only has the literal, bound to a variable.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let _v = 1.5e3_f64;
    t(9);
}
