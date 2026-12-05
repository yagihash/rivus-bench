use crate::rt::{d, p, t};

// A function of the fixture that a guard calls: it is a call made while the arm is being tried.
fn half(x: i32) -> i32 {
    let _a = p("fixture.rs:4:4 half");
    t(10);
    x / 2
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut o = None;
    if d() {
        o = Some(2);
    }
    if d() {
        o = Some(4);
    }
    if d() {
        o = Some(7);
    }
    // The guard is a chain of conditions (edition 2024): `let` tests the result of a call, `&&` goes on only if it matched. When the guard is
    // false the next arm is tried.
    match o {
        Some(x)
            if let 1..=2 = half(x)
                && x > 3 =>
        {
            t(2);
        }
        Some(_) => {
            t(3);
        }
        None => {
            t(4);
        }
    }
    t(9);
}
