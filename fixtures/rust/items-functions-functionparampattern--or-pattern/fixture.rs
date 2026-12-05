use crate::rt::{d, p, t};

// The parameter is an or-pattern in parentheses; the alternatives together cover every value of the type, so the call always binds `x`.
fn take(
    (Ok(x)
    | Err(x)): Result<i32, i32>,
) {
    let _a = p("fixture.rs:4:4 take");
    t(2);
    if x > 1 {
        t(3);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut r: Result<i32, i32> = Ok(1);
    if d() {
        r = Err(2);
    }
    take(r);
    t(9);
}
