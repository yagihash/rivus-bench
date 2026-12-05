use crate::rt::{d, p, t};

// On a type of the fixture the operator calls the method of std::ops::Neg that the fixture implements: an
// implicit call. On integers and bool it is built in and calls nothing of the fixture.
struct P {
    v: i32,
}

impl std::ops::Neg for P {
    type Output = P;
    fn neg(self) -> P {
        let _a = p("fixture.rs:11:8 neg");
        t(6);
        P { v: 0 - self.v }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    let l = P { v: 6 };
    let _q = -l;
    // -i32::MIN overflows, which panics in a debug build.
    let mut a: i32 = 6;
    if d() {
        a = i32::MIN;
    }
    let b = -a;
    t(100 + b);
    t(9);
}
