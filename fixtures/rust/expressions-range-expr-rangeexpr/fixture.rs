use crate::rt::{d, p, t};

fn lo() -> i32 {
    let _a = p("fixture.rs:3:4 lo");
    t(5);
    1
}

fn hi() -> i32 {
    let _a = p("fixture.rs:9:4 hi");
    t(6);
    3
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    // a..b: both operands are evaluated, the start first; the end is not in the range.
    let r = (lo() + n)
        ..hi();
    t(100 + r.start * 10 + r.end);
    t(9);
}
