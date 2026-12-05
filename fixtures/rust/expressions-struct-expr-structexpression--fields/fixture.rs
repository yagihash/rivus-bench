use crate::rt::{p, t};

struct P {
    x: i32,
    y: i32,
}

fn one() -> i32 {
    let _a = p("fixture.rs:8:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:14:4 two");
    t(6);
    2
}

fn base() -> P {
    let _a = p("fixture.rs:20:4 base");
    t(7);
    P { x: 30, y: 40 }
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    // The fields are evaluated in the order they are written, not in the order of the declaration.
    let s = P {
        y: two(),
        x: one(),
    };
    t(100 + s.x * 10 + s.y / 10);
    t(9);
}
