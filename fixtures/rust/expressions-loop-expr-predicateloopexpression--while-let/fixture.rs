use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // The loop ends when the pattern no longer matches: pop gives None.
    let mut v = vec![1, 2];
    while let Some(x) = v.pop() {
        t(2);
        if d() {
            t(3);
        }
    }
    t(9);
}
