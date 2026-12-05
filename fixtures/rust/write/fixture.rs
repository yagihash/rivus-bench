use crate::rt::{d, p, t};

use std::fmt;
use std::fmt::Write; // trait in scope

// `write!` into a String calls the `Display::fmt` / `Debug::fmt` of the fixture type.
struct P {
    v: i32,
}

impl fmt::Display for P {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:12:8 fmt");
        t(10);
        f.write_str("P")
    }
}

impl fmt::Debug for P {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:20:8 fmt");
        t(11);
        f.write_str("P")
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    let x = P { v: 1 };
    let mut s = String::new();
    let _r = write!(s, "{}", x);
    if d() {
        let _q = write!(s, "{:?}", x);
    }
    t(2);
    t(9);
}
