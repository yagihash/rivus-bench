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
    // a..=b: the end is in the range.
    let r = (lo() + n)
        ..=hi();
    let s = *r.start();
    let e = *r.end();
    t(100 + s * 10 + e);
    t(9);
}
