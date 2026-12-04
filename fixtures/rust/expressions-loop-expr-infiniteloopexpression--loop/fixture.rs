use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Left by break; there is no condition.
    let mut n = 0;
    loop {
        t(2);
        if n >= 2 || d() {
            t(3);
            break;
        }
        t(4);
        n += 1;
    }
    t(9);
}
