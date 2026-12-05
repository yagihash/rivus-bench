use crate::rt::{d, p, t};

use std::fmt;

// `format!` builds a String with the `Display::fmt` and `Debug::fmt` of the fixture type; no call to them is written.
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

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let x = P { v: 1 };
    let a = format!("{}", x);
    let mut b = String::new();
    if d() {
        b = format!("{:?}", x);
    }
    if a != b {
        t(2);
    } else {
        t(3);
    }
    t(9);
}
