use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut tp = ((1, 2), 3);
    if d() {
        tp.0.1 = 5;
    }
    // A position selects an element of a tuple; it can be repeated for a nested tuple.
    let v = tp.0.1 + tp.1;
    t(100 + v);
    t(9);
}
