use crate::rt::{d, p, t};

// The parentheses make the sum happen before the product: the result is (a + 1) * 2, not a + 2.
fn one() -> i32 {
    let _a = p("fixture.rs:4:4 one");
    t(5);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut a = 3;
    if d() {
        a = 4;
    }
    let r = (a +
        one()) * 2;
    t(100 + r);
    t(9);
}
