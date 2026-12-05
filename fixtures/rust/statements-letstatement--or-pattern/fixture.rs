use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut r: Result<i32, i32> = Ok(1);
    if d() {
        r = Err(2);
    }
    // An or-pattern in `let` has to be irrefutable as a whole: together the alternatives cover every value of the type.
    let (
        Ok(x)
        | Err(x)
    ) = r;
    if x > 1 {
        t(2);
    }
    t(9);
}
