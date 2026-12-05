use crate::rt::{d, p, t};

// A static is one place for the whole run, initialised by a constant expression.
static LIMIT: i32 = 3 * 2;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
    let mut n = 1;
    if d() {
        n = LIMIT;
    }
    t(100 + n);
    t(9);
}
