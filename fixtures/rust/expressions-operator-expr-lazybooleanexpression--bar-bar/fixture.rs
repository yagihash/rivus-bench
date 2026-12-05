use crate::rt::{d, p, t};

// Short-circuit: the right operand runs only if the left one does not decide the result. Both operands
// are calls with a mark and a decision of their own.
fn left() -> bool {
    let _a = p("fixture.rs:5:4 left");
    t(4);
    d()
}

fn right() -> bool {
    let _a = p("fixture.rs:11:4 right");
    t(5);
    d()
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    if left()
        || right() {
        t(2);
    } else {
        t(3);
    }
    t(9);
}
