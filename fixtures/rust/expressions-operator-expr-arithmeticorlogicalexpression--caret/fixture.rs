use crate::rt::{d, p, t};
// The operator is ^ (the lexeme of the row's variant). On a type of the fixture the operator calls the method of
// std::ops::BitXor that the fixture implements: an implicit call.
struct P {
    v: u8,
}

impl std::ops::BitXor for P {
    type Output = P;
    fn bitxor(self, o: P) -> P {
        let _a = p("fixture.rs:10:8 bitxor");
        t(6);
        P { v: self.v ^ o.v }
    }
}

// On u8 the operator is built in: no function of the fixture is called by it, apart from the call that is the right
// operand, so that a run shows that the operands are evaluated left to right. The left operand is 255 or 6: `+` and `*`
// overflow on 255, which panics in a debug build (the panic is an end of the run, and of the call of fixture).
fn right() -> u8 {
    let _a = p("fixture.rs:20:4 right");
    t(5);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let l = P { v: 6 };
    let r = P { v: 2 };
    let _q = l ^ r;
    let mut a: u8 = 6;
    if d() {
        a = 255;
    }
    let r = a ^
        right();
    t(100 + r as i32);
    t(9);
}
