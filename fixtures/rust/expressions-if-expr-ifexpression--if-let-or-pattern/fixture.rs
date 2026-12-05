use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut o = Some(1);
    if d() {
        o = Some(2);
    }
    if d() {
        o = Some(3);
    }
    // The pattern has alternatives: the branch is taken when either one matches (`Some(1)` or `Some(2)`), and the `else` branch when none does (`Some(3)`).
    if let Some(1) | Some(2) = o {
        t(2);
    } else {
        t(3);
    }
    t(9);
}
