use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut a = 1;
    if d() {
        a = 2;
    }
    // A block is an expression: its value is the tail expression, which has no `;`. The statements before it run in order.
    let v = {
        t(2);
        let b = a + 1;
        b * 2
    };
    t(100 + v);
    t(9);
}
