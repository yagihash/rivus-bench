use crate::rt::{d, p, t};
// The pattern is a literal: the arm is taken when the value equals it. The value is b'b' or, when d() says so, b'a', so that the
// arm can fail. A negative number is the literal with its `-`, which is part of the pattern (it calls no Neg).
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut v: u8 = b'b';
    if d() {
        v = b'a';
    }
    match v {
        b'a' => {
            t(2);
        }
        _ => {
            t(3);
        }
    }
    t(9);
}
