use crate::rt::{d, p, t};

// The operator is >> (the lexeme of the row's variant). The right operand is a call, so that a run shows that
// the operands are evaluated left to right. The left operand is 255 or 6 (u8): `+` and `*` overflow on 255, which
// panics in a debug build (the panic is an end of the run, and of the call of fixture).
fn right() -> u8 {
    let _a = p("fixture.rs:6:4 right");
    t(5);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let mut a: u8 = 6;
    if d() {
        a = 255;
    }
    let r = a >>
        right();
    t(100 + r as i32);
    t(9);
}
