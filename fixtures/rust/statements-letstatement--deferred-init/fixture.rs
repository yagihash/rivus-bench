use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Declared without a value: it has to be assigned once on every path before it is read.
    let x;
    if d() {
        x = 2;
    } else {
        x = 3;
    }
    t(x);
    t(9);
}
