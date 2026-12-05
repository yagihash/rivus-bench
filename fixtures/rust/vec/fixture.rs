use crate::rt::{d, p, t};

use std::fmt;

// `vec![x; n]` fills the vector with the `Clone::clone` of the fixture type, which std calls.
struct P {
    v: i32,
}

impl Clone for P {
    fn clone(&self) -> P {
        let _a = p("fixture.rs:11:8 clone");
        t(10);
        P { v: self.v }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    let x = P { v: 1 };
    let v = vec![x; 3];
    if v.len() == 3 {
        t(2);
    }
    t(9);
}
