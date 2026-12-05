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
    // The elements are evaluated in the order they are written.
    let a = [
        two(),
        one(),
    ];
    t(100 + a[0] * 10 + a[1]);
    t(9);
}
