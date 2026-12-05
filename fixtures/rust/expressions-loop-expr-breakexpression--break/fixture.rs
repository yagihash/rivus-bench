use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // An unlabeled break leaves the innermost loop only.
    let mut n = 0;
    while n < 2 {
        n += 1;
        t(2);
        let mut m = 0;
        while m < 2 {
            m += 1;
            t(3);
            if d() {
                t(4);
                break;
            }
        }
        t(5);
    }
    t(9);
}
