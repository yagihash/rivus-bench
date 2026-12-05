use crate::rt::{d, p, t};

// A discriminant is a constant, the value of a variant cast to an integer; without one it counts up from the one before.
enum Level {
    Low = 3,
    Mid,
    High = 10,
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut l = Level::Low;
    if d() {
        l = Level::Mid;
    }
    t(100 + l as i32);
    t(200 + Level::High as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

enum FlK {
    X = 1,
    Y = 5,
    Z,
}

pub fn flow_select() {
    let _a = p("fixture.rs:32:8 flow_select");
    let n: i64 = source() & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:45:8 ctrl_1");
    let n: i64 = 10 & 1;
    let u: i64 = source();
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}
