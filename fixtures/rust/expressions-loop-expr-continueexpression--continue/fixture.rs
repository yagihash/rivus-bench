use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // An unlabeled continue starts the next iteration of the innermost loop only.
    let mut n = 0;
    while n < 2 {
        n += 1;
        t(2);
        let mut m = 0;
        while m < 2 {
            m += 1;
            if d() {
                t(3);
                continue;
            }
            t(4);
        }
        t(5);
    }
    t(9);
}
