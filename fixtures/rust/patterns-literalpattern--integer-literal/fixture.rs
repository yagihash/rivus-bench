use crate::rt::{d, p, t};
// The pattern is a literal: the arm is taken when the value equals it. The value is 7 or, when d() says so, -0x2a_i32, so that the
// arm can fail. A negative number is the literal with its `-`, which is part of the pattern (it calls no Neg).
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut v: i32 = 7;
    if d() {
        v = -0x2a_i32;
    }
    match v {
        -0x2a_i32 => {
            t(2);
        }
        _ => {
            t(3);
        }
    }
    t(9);
}
