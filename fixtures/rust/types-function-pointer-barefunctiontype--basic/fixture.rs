use crate::rt::{d, p, t};

// Two functions of one type: the pointer holds one of them, and the call `f(10)` has the callee that the decision chose.
fn inc(x: i32) -> i32 {
    let _a = p("fixture.rs:4:4 inc");
    t(2);
    x + 1
}

fn dec(x: i32) -> i32 {
    let _a = p("fixture.rs:10:4 dec");
    t(3);
    x - 1
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let mut f: fn(i32) -> i32 = inc;
    if d() {
        f = dec;
    }
    let y = f(10);
    t(100 + y);
    t(9);
}
