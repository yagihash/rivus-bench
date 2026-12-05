use crate::rt::{d, p, t};

use std::fmt;

// `println!` formats its arguments through `Display::fmt` and `Debug::fmt` of the fixture type: std's formatting
// machinery calls the impls written here, and the source has no call to them.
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
    println!("{}", x);
    if d() {
        println!("{:?}", x);
    }
    t(9);
}
