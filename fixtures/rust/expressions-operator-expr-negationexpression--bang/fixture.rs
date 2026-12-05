use crate::rt::{d, p, t};

// On a type of the fixture the operator calls the method of std::ops::Not that the fixture implements: an
// implicit call. On integers and bool it is built in and calls nothing of the fixture.
struct P {
    v: i32,
}

impl std::ops::Not for P {
    type Output = P;
    fn not(self) -> P {
        let _a = p("fixture.rs:11:8 not");
        t(6);
        P { v: 1 - self.v }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    let l = P { v: 0 };
    let _q = !l;
    let mut a = false;
    if d() {
        a = true;
    }
    if !a {
        t(2);
    } else {
        t(3);
    }
    t(9);
}
