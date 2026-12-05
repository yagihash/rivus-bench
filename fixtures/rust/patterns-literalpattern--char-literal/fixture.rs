use crate::rt::{d, p, t};
// The pattern is a literal: the arm is taken when the value equals it. The value is 'b' or, when d() says so, 'a', so that the
// arm can fail. A negative number is the literal with its `-`, which is part of the pattern (it calls no Neg).
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut v: char = 'b';
    if d() {
        v = 'a';
    }
    match v {
        'a' => {
            t(2);
        }
        _ => {
            t(3);
        }
    }
    t(9);
}
