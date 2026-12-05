use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 2;
    }
    if d() {
        n = 5;
    }
    // A range pattern is a test on the value, with the ends in the range.
    match n {
        0..=1 => {
            t(2);
        }
        2..=4 => {
            t(3);
        }
        _ => {
            t(4);
        }
    }
    t(9);
}
