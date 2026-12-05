use crate::rt::{d, p, t};

use std::cmp::Ordering;

// The operator is <= (the lexeme of the row's variant). On a type of the fixture it calls the PartialEq and
// PartialOrd that the fixture implements: `==` calls `eq`; `<` calls the provided `PartialOrd::lt` of std, which calls the
// `partial_cmp` of the fixture (the only method of PartialOrd that is written here), and so for `<=`, `>` and `>=`; `!=`
// calls the provided `ne`, which calls `eq`. The call that std makes into the fixture is an implicit call.
struct P {
    v: i32,
}

impl PartialEq for P {
    fn eq(&self, o: &P) -> bool {
        let _a = p("fixture.rs:14:8 eq");
        t(6);
        self.v == o.v
    }
}

impl PartialOrd for P {
    fn partial_cmp(&self, o: &P) -> Option<Ordering> {
        let _a = p("fixture.rs:22:8 partial_cmp");
        t(7);
        self.v.partial_cmp(&o.v)
    }
}

// On integers the operator is built in: no function of the fixture is called by it. The left operand is 1, 2 or 3 and the
// right one is 2: both outcomes of every comparison.
fn right() -> i32 {
    let _a = p("fixture.rs:31:4 right");
    t(5);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:37:8 fixture");
    t(1);
    let l = P { v: 1 };
    let r = P { v: 2 };
    let _c = l <= r;
    let mut a = 2;
    if d() {
        a = 1;
    } else if d() {
        a = 3;
    }
    if a <= right() {
        t(2);
    } else {
        t(3);
    }
    t(9);
}
