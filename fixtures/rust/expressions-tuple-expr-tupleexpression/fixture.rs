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
    // The operands are evaluated in the order they are written.
    let tp = (
        two(),
        one(),
        3,
    );
    t(100 + tp.0 * 100 + tp.1 * 10 + tp.2);
    t(9);
}
