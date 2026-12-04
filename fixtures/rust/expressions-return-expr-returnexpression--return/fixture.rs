use crate::rt::{d, p, t};

// Leaves the loop and the function at once: the call ends with `return` before the closing brace.
fn early() {
    let _a = p("fixture.rs:4:4 early");
    t(10);
    let mut n = 0;
    loop {
        t(11);
        if n >= 1 || d() {
            t(12);
            return;
        }
        n += 1;
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    early();
    t(9);
}
