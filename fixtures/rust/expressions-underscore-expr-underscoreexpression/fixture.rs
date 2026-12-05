use crate::rt::{p, t};

fn one() -> i32 {
    let _a = p("fixture.rs:3:4 one");
    t(5);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    // `_ = e;` evaluates e and drops the value; nothing is bound.
    _ = one();
    t(9);
}
