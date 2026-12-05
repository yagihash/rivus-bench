use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // continue with the label goes to the next iteration of the outer loop, from inside the inner one.
    let mut n = 0;
    'outer: while n < 2 {
        n += 1;
        t(2);
        let mut m = 0;
        while m < 2 {
            m += 1;
            t(3);
            if d() {
                t(4);
                continue 'outer;
            }
            t(5);
        }
        t(6);
    }
    t(9);
}
