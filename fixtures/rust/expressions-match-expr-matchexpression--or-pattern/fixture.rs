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
    // An arm with alternatives is taken when one of them matches.
    match n {
        0 | 1 => {
            t(2);
        }
        2 | 3 => {
            t(3);
        }
        _ => {
            t(4);
        }
    }
    t(9);
}
