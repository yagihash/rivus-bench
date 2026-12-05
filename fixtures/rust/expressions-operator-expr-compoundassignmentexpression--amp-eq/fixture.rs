use crate::rt::{d, p, t};
// The operator is &= (the lexeme of the row's variant). On a type of the fixture it calls the method of
// std::ops::BitAndAssign that the fixture implements: an implicit call.
struct P {
    v: u8,
}

impl std::ops::BitAndAssign for P {
    fn bitand_assign(&mut self, o: P) {
        let _a = p("fixture.rs:9:8 bitand_assign");
        t(6);
        self.v &= o.v;
    }
}

// On u8 the operator is built in: no function of the fixture is called by it, apart from the call that is the right
// operand. The left operand is 255 or 6: `+=` and `*=` overflow on 255, which panics in a debug build.
fn right() -> u8 {
    let _a = p("fixture.rs:18:4 right");
    t(5);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut l = P { v: 6 };
    let r = P { v: 2 };
    l &= r;
    let mut a: u8 = 6;
    if d() {
        a = 255;
    }
    a &=
        right();
    t(100 + a as i32);
    t(9);
}
