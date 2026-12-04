use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // A label lets continue start the next iteration of the outer loop from the inner one.
    let mut n = 0;
    'outer: while n < 2 {
        n += 1;
        t(2);
        let mut m = 0;
        while m < 2 {
            m += 1;
            if d() {
                t(3);
                continue 'outer;
            }
            t(4);
        }
        t(5);
    }
    t(9);
}
