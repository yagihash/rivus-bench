use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut o = None;
    if d() {
        o = Some(1);
    }
    if let Some(x) = o {
        t(2);
    } else {
        t(3);
    }
    t(9);
}
