use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    // The arms are tried in order; the last one catches what the others do not.
    match n {
        0 => {
            t(2);
        }
        1 => {
            t(3);
        }
        _ => {
            t(4);
        }
    }
    t(9);
}
