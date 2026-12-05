use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    let mut m = 0;
    if d() {
        m = 1;
    }
    // A guard that is false falls on to the next arm, in the end to `_`.
    match n {
        1 if m > 0 => {
            t(2);
        }
        1 => {
            t(3);
        }
        0 if m > 0 => {
            t(4);
        }
        _ => {
            t(5);
        }
    }
    t(9);
}
