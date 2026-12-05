use crate::rt::{d, p, t};

// The operator is != (the lexeme of the row's variant). The left operand is 1, 2 or 3 and the right one is 2: both
// outcomes of every comparison. The operands are integers of std: no function of the fixture is called by the operator.
fn right() -> i32 {
    let _a = p("fixture.rs:5:4 right");
    t(5);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:11:8 fixture");
    t(1);
    let mut a = 2;
    if d() {
        a = 1;
    } else if d() {
        a = 3;
    }
    if a != right() {
        t(2);
    } else {
        t(3);
    }
    t(9);
}
