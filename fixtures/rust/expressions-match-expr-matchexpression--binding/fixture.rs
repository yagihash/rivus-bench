use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 2;
    }
    if d() {
        n = 3;
    }
    // `small @ 1..=3` binds the matched value to a name and tests the sub-pattern on it.
    match n {
        small @ 1..=3 => {
            t(2);
            if small > 2 {
                t(3);
            }
        }
        _ => {
            t(4);
        }
    }
    t(9);
}
