use crate::rt::{d, p, t};
// The pattern is a literal: the arm is taken when the value equals it. The value is 0.5 or, when d() says so, -1.5e3_f64, so that the
// arm can fail. A negative number is the literal with its `-`, which is part of the pattern (it calls no Neg).
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut v: f64 = 0.5;
    if d() {
        v = -1.5e3_f64;
    }
    match v {
        -1.5e3_f64 => {
            t(2);
        }
        _ => {
            t(3);
        }
    }
    t(9);
}
