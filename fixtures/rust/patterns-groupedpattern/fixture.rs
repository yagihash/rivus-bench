use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut o = None;
    if d() {
        o = Some(1);
    }
    if d() {
        o = Some(5);
    }
    // The parentheses group a pattern; after `&` they are needed to keep the alternatives under it (`&1 | 2` would be `(&1) | 2`).
    match o.as_ref() {
        Some(&(1 | 2)) => {
            t(2);
        }
        Some((n)) => {
            t(*n);
        }
        None => {
            t(4);
        }
    }
    t(9);
}
