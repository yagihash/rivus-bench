use crate::rt::{p, t};

fn one() -> i32 {
    let _a = p("fixture.rs:3:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:9:4 two");
    t(6);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    // [x; N] evaluates x once and copies the value N times.
    let a = [two(); 3];
    t(100 + a[0] + a[1] + a[2]);
    t(9);
}
