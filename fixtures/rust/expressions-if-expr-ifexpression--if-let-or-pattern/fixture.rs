use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut r: Result<i32, i32> = Ok(1);
    if d() {
        r = Err(2);
    }
    // The pattern has alternatives: the branch is taken when one of them matches, and `x` is bound in either.
    if let Ok(x) | Err(x) = r {
        t(2);
        if x > 1 {
            t(3);
        }
    } else {
        t(4);
    }
    t(9);
}
