use crate::rt::{d, p, t};

use std::fmt;

// `assert_eq!` compares with the `PartialEq::eq` of the fixture type, and on a difference formats both sides with its `Debug::fmt`.
struct P {
    v: i32,
}

impl fmt::Display for P {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:11:8 fmt");
        t(10);
        f.write_str("P")
    }
}

impl fmt::Debug for P {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:19:8 fmt");
        t(11);
        f.write_str("P")
    }
}

impl PartialEq for P {
    fn eq(&self, o: &P) -> bool {
        let _a = p("fixture.rs:27:8 eq");
        t(12);
        self.v == o.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:34:8 fixture");
    t(1);
    let x = P { v: 1 };
    let y = P { v: if d() { 1 } else { 2 } };
    assert_eq!(x, y);
    t(9);
}
