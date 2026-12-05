use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // The loop goes on while one of the alternatives matches; it ends at the 3, which matches none (and at None).
    let mut v = vec![3, 1, 2];
    while let Some(1 | 2) = v.pop() {
        t(2);
        if d() {
            t(3);
        }
    }
    t(9);
}
