use crate::rt::{d, p, t};
// The pattern is a literal: the arm is taken when the value equals it. The value is b"cd" or, when d() says so, br"a\n", so that the
// arm can fail. A negative number is the literal with its `-`, which is part of the pattern (it calls no Neg).
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut v: &[u8] = b"cd";
    if d() {
        v = br"a\n";
    }
    match v {
        br"a\n" => {
            t(2);
        }
        _ => {
            t(3);
        }
    }
    t(9);
}
